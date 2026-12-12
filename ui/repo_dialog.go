package ui

import (
	"coffer/internal/forge"
	"coffer/internal/vault"
	"fmt"
	"strings"
	"sync"
	"time"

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

func (d *repoDialog) content() giode.Element {
	kids := []giode.Element{dialogHeader("git-branch", "#A78BFA", "Add apps from your repositories",
		"Each repository picked becomes an app linked to it; its bundle and team IDs are read from its Xcode project.")}
	if len(d.kinds) > 1 {
		kids = append(kids, d.tabs)
	}

	kids = append(kids, searchableList(d.search, d.list, 340))
	if d.err != "" {
		kids = append(kids, errorLine(d.err))
	}

	n := d.count()

	label := "Add apps"
	if n > 0 {
		label = "Add " + plural(n, "app")
	}

	d.add.set(label, "plus").setDisabled(n == 0)
	kids = append(kids, giode.Row(giode.Styles{Width: -1, Justify: giode.JustifyEnd, Gap: 8, Margin: giode.Inset{Top: 4}}, d.cancel, d.add))

	return giode.Stack(giode.Styles{Gap: 16, Width: -1}, kids...)
}

func (d *repoDialog) rows() giode.Element {
	note := func(msg string) giode.Element {
		return giode.Box(giode.Styles{Width: -1, Padding: giode.UniformInset(20)}, giode.Text(msg, mutedText))
	}

	if d.loading[d.kind] {
		return giode.Row(giode.Styles{Width: -1, Gap: 10, Align: giode.AlignCenter, Padding: giode.UniformInset(20)},
			d.spin, giode.Text("Loading repositories…", mutedText))
	}

	repos := d.visible()
	if len(repos) == 0 {
		if _, ok := d.repos[d.kind]; !ok {
			return note("")
		}

		if d.search.Text() != "" {
			return note("No repositories match")
		}

		return note("The token can't see any repositories")
	}

	kids := make([]giode.Element, 0, len(repos))
	for _, repo := range repos {
		path := repo.Path
		row := giode.Keyed(d, string(d.kind)+"/"+path, func() *giode.PressableElement {
			return giode.Pressable(func(s giode.PressState) giode.Element { return d.row(path, s) }).
				OnPrimaryClick(func(giode.ClickEvent) {
					if d.linked(path) == nil {
						d.picked[path] = !d.picked[path]
					}
				})
		})
		kids = append(kids, row)
	}

	return giode.Stack(giode.Styles{Width: -1, Gap: 1, Padding: giode.Inset{Left: 4, Right: 10, Top: 4, Bottom: 6}}, kids...)
}

func (d *repoDialog) find(path string) (forge.Repo, bool) {
	for _, r := range d.repos[d.kind] {
		if r.Path == path {
			return r, true
		}
	}

	return forge.Repo{}, false
}

func (d *repoDialog) row(path string, s giode.PressState) giode.Element {
	repo, ok := d.find(path)
	if !ok {
		return giode.Box(giode.Styles{})
	}

	app := d.linked(path)
	on := d.picked[path]
	bg := ""

	switch {
	case on:
		bg = "theme.selected"
	case s.Hovered && app == nil:
		bg = "theme.hover"
	}

	var mark giode.Element = giode.Box(giode.Styles{Width: 16, Height: 16, BorderRadius: 4, BorderWidth: 1, BorderColor: "theme.faint"})
	if on {
		mark = giode.Box(giode.Styles{Width: 16, Height: 16, BorderRadius: 4, Background: "theme.primary", Align: giode.AlignCenter, Justify: giode.JustifyCenter},
			icon("check", 12, "#FFFFFF"))
	}

	sub := []string{}
	if repo.Description != "" {
		sub = append(sub, repo.Description)
	}

	if !repo.Updated.IsZero() {
		sub = append(sub, "updated "+ago(repo.Updated, time.Now()))
	}

	text := []giode.Element{giode.Row(giode.Styles{Gap: 6, Align: giode.AlignCenter},
		giode.Text(repo.Path, giode.Styles{Color: "theme.text", FontSize: 13, FontWeight: giode.FontWeightSemiBold}),
		privacyIcon(repo.Private))}
	if len(sub) > 0 {
		text = append(text, giode.Text(strings.Join(sub, " · "), giode.Styles{Color: "theme.muted", FontSize: 11.5, MaxLines: 1, TextOverflow: giode.TextOverflowEllipsis}))
	}

	kids := []giode.Element{mark, giode.Stack(giode.Styles{FlexGrow: 1, Width: -1, Gap: 2}, text...)}

	st := giode.Styles{
		Width: -1, Align: giode.AlignCenter, Gap: 11, Wrap: giode.WrapNoWrap, Padding: giode.SymmetricInset(10, 8),
		BorderRadius: 7, Background: bg, Cursor: giode.CursorPointer,
	}
	if app != nil {
		kids[0] = giode.Box(giode.Styles{Width: 16})
		kids = append(kids, tag("added · "+app.Name, "theme.faint"))
		st.Cursor = giode.CursorDefault
		st.Opacity = 0.6
	}

	return giode.Row(st, kids...)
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

// commit adds an app for each picked repository and reads their IDs in
// the background.
func (d *repoDialog) commit() {
	r := d.root
	team := r.data.UsualTeamID()

	news := d.newApps(team)
	if len(news) == 0 {
		return
	}

	before := len(r.data.Apps)
	for _, n := range news {
		r.data.Apps = append(r.data.Apps, n.app)
	}

	if !r.save() {
		clear(r.data.Apps[before:])
		r.data.Apps = r.data.Apps[:before]
		return
	}

	d.close()
	r.selectApp(news[0].app.ID)
	r.toasts.Show(giode.ToastSuccess, "Added "+plural(len(news), "app")+" — reading their bundle IDs…")
	r.detectApps(d.lister(d.kind), team, news)
}

// repoApp is an app added for a repository.
type repoApp struct {
	app  *vault.App
	repo forge.Repo
}

// newApps makes an app for each picked repository not linked yet.
func (d *repoDialog) newApps(team string) []repoApp {
	r := d.root

	var news []repoApp

	for _, repo := range d.repos[d.kind] {
		if !d.picked[repo.Path] || d.linked(repo.Path) != nil {
			continue
		}

		a := &vault.App{
			ID: vault.NewID(), Name: repo.Name, TeamID: team, Created: time.Now(),
			Color: (len(r.data.Apps) + len(news)) % len(accents),
		}
		if d.kind == forgeGitHub {
			a.GitHubRepo = repo.Path
		} else {
			a.GitLabProject = repo.Path
		}

		news = append(news, repoApp{a, repo})
	}

	return news
}

// detectApps reads each new app's IDs from its repository, four at a
// time, and fills in what the app still lacks.
func (r *Root) detectApps(l forge.Lister, team string, news []repoApp) {
	space := r.data

	ctx, cancel := r.background(2 * time.Minute)
	go func() {
		defer cancel()

		found := make([]forge.Detected, len(news))

		var wg sync.WaitGroup

		sem := make(chan struct{}, 4)

		for i, n := range news {
			if ctx.Err() != nil {
				break
			}
			sem <- struct{}{}
			wg.Go(func() {
				defer func() { <-sem }()

				found[i], _ = l.Detect(ctx, n.repo) // a repository the token can't read is left as it is
			})
		}

		wg.Wait()
		r.app.Post(func() {
			if r.data != space {
				return // locked, or another profile
			}

			original := make([]vault.App, len(news))
			for i, n := range news {
				original[i] = *n.app
			}
			ids := applyDetected(space, team, news, found)
			if !r.save() {
				for i, n := range news {
					*n.app = original[i]
				}
				return
			}
			if ids == 0 {
				r.toasts.Show(giode.ToastInfo, "No bundle IDs found in those repositories; add them in each app's settings")
				return
			}

			r.toasts.Show(giode.ToastSuccess, fmt.Sprintf("Found bundle IDs for %d of %s", ids, plural(len(news), "app")))
		})
	}()
}

// applyDetected fills in the IDs found for news, keeping what the user
// set meanwhile, and returns how many bundle IDs it filled in.
func applyDetected(space *vault.Space, team string, news []repoApp, found []forge.Detected) int {
	ids := 0

	for i, n := range news {
		a, det := n.app, found[i]
		if space.FindApp(a.ID) != a {
			continue
		}

		if det.BundleID != "" && a.BundleID == "" {
			a.BundleID = det.BundleID
			ids++
		}

		if det.TeamID != "" && (a.TeamID == "" || a.TeamID == team) {
			a.TeamID = det.TeamID
		}

		if det.Name != "" && a.Name == n.repo.Name {
			a.Name = det.Name
		}
	}

	return ids
}
