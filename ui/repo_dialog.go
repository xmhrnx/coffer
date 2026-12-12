package ui

import (
	"strings"
	"time"

	"coffer/internal/forge"
	"coffer/internal/vault"

	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2"
)

// repoDialog lists the repositories a connected GitHub or GitLab
// account can see and adds the ones picked as apps, linked to their
// repository, then reads each one's bundle and team IDs from its files.
type repoDialog struct {
	root   *Root
	isOpen bool
	dialog *giode.DialogElement

	kinds   []forgeKind // the connected services
	tabs    *giode.SegmentedElement
	kind    forgeKind
	loading map[forgeKind]bool // services whose list is being fetched
	err     string
	repos   map[forgeKind][]forge.Repo
	picked  map[string]bool // by repository path
	loadGen int             // drops replies to an earlier open

	search *giode.InputElement
	list   *giode.ScrollElement
	spin   giode.Element
	cancel *pillButton
	add    *pillButton
}

func newRepoDialog(r *Root) *repoDialog {
	d := &repoDialog{root: r}
	d.search = giode.Input.Text("Filter repositories", giode.Styles{
		Background: "transparent", BorderColor: "transparent", Color: "theme.text", FontSize: 13,
		Padding: giode.SymmetricInset(4, 7),
	})
	d.spin = giode.Spinner(giode.Styles{Width: 16, Height: 16, Color: "theme.primary"})
	d.list = giode.Scroll(d.rows, giode.Styles{ScrollBar: giode.ScrollBar{Width: 5, ThumbColor: "theme.border"}})
	d.cancel = newPillButton("Cancel", "", toneQuiet).large().handle(d.close)
	d.add = newPillButton("Add apps", "plus", tonePrimary).large().handle(d.commit)
	d.dialog = giode.Dialog(&d.isOpen, d.content, dialogPanel.With(giode.Styles{Width: 600})).Padding(giode.UniformInset(24))

	return d
}

// open shows the dialog for the connected services, or asks for a
// token when none is.
func (d *repoDialog) open() {
	acc := d.root.data.Accounts

	d.kinds = nil
	if acc.GitHubToken != "" {
		d.kinds = append(d.kinds, forgeGitHub)
	}

	if acc.GitLabToken != "" {
		d.kinds = append(d.kinds, forgeGitLab)
	}

	if len(d.kinds) == 0 {
		d.root.settingsDlg.open("Connect GitHub or GitLab to add apps from your repositories")
		return
	}

	labels := make([]string, len(d.kinds))
	for i, k := range d.kinds {
		labels[i] = string(k)
	}

	d.tabs = giode.Input.Segmented(labels...).OnChange(func(i int) { d.show(d.kinds[i]) })
	d.tabs.Styles(giode.Styles{Width: -1, FontSize: 13})
	d.loadGen++
	d.repos = map[forgeKind][]forge.Repo{}
	d.loading = map[forgeKind]bool{}
	d.picked = map[string]bool{}
	d.search.SetText("")
	d.isOpen = true
	d.show(d.kinds[0])
	d.search.Focus()
}

func (d *repoDialog) close() { d.isOpen = false; d.loadGen++; d.repos = nil; d.picked = nil }

// Layout lays the dialog out; it paints over the window while open.
func (d *repoDialog) Layout(gtx layout.Context) layout.Dimensions { return d.dialog.Layout(gtx) }

// demoLister stands in for GitHub and GitLab in demo builds.
var demoLister func(forgeKind) forge.Lister

func (d *repoDialog) lister(k forgeKind) forge.Lister {
	if demoLister != nil {
		return demoLister(k)
	}

	acc := d.root.data.Accounts
	if k == forgeGitLab {
		return forge.GitLab{Token: acc.GitLabToken, BaseURL: acc.GitLabURL}
	}

	return forge.GitHub{Token: acc.GitHubToken}
}

// show switches to k's repositories, loading them the first time.
func (d *repoDialog) show(k forgeKind) {
	d.kind, d.err = k, ""
	d.picked = map[string]bool{}
	d.list.ScrollTo(0)

	if _, ok := d.repos[k]; ok || d.loading[k] {
		return
	}

	d.loading[k] = true
	gen, l := d.loadGen, d.lister(k)

	ctx, cancel := d.root.background(time.Minute)
	go func() {
		defer cancel()

		repos, err := l.Repos(ctx)

		d.root.app.Post(func() {
			if gen != d.loadGen {
				return
			}

			delete(d.loading, k)

			if err != nil {
				if d.kind == k {
					d.err = sentence(err.Error())
				}

				return
			}

			d.repos[k] = repos
		})
	}()
}

// linked returns the app already linked to path on the shown service.
func (d *repoDialog) linked(path string) *vault.App {
	for _, a := range d.root.data.Apps {
		if (d.kind == forgeGitHub && strings.EqualFold(a.GitHubRepo, path)) || (d.kind == forgeGitLab && strings.EqualFold(a.GitLabProject, path)) {
			return a
		}
	}

	return nil
}

func (d *repoDialog) visible() []forge.Repo {
	q := strings.ToLower(strings.TrimSpace(d.search.Text()))

	var out []forge.Repo

	for _, r := range d.repos[d.kind] {
		if q == "" || strings.Contains(strings.ToLower(r.Path+" "+r.Description), q) {
			out = append(out, r)
		}
	}

	return out
}

func (d *repoDialog) count() int {
	n := 0

	for _, on := range d.picked {
		if on {
			n++
		}
	}

	return n
}

func (d *repoDialog) find(path string) (forge.Repo, bool) {
	for _, r := range d.repos[d.kind] {
		if r.Path == path {
			return r, true
		}
	}

	return forge.Repo{}, false
}

func privacyIcon(private bool) giode.Element {
	if private {
		return icon("lock", 11, "theme.faint")
	}

	return icon("globe", 11, "theme.faint")
}

// ago says how long before now t was, roughly.
func ago(t, now time.Time) string {
	d := now.Sub(t)
	switch {
	case d < time.Hour:
		return "just now"
	case d < 24*time.Hour:
		return plural(int(d.Hours()), "hour") + " ago"
	case d < 60*24*time.Hour:
		return plural(int(d.Hours()/24), "day") + " ago"
	case d < 365*24*time.Hour:
		return plural(int(d.Hours()/24/30), "month") + " ago"
	}

	return plural(int(d.Hours()/24/365), "year") + " ago"
}
