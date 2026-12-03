package ui

import (
	"strings"
	"time"

	"gioui.org/layout"
	"github.com/xmhrnx/giode"

	"coffer/internal/vault"
)

// appDialog creates an app or edits one's name, IDs, color and notes.
type appDialog struct {
	root    *Root
	isOpen  bool
	dialog  *giode.DialogElement
	editing *vault.App // nil when creating
	color   int
	err     string

	name     *giode.InputElement
	bundleID *giode.InputElement
	teamID   *giode.InputElement
	notes    *giode.InputElement
	github   *giode.InputElement
	gitlab   *giode.InputElement
	cancel   *pillButton
	save     *pillButton
}

func newAppDialog(r *Root) *appDialog {
	d := &appDialog{root: r}
	d.name = giode.Input.Text("Driftwood", fieldStyles).Submit(func(string) { d.commit() })
	d.bundleID = giode.Input.Text("com.example.app", fieldStyles.With(giode.Styles{FontFamily: "Go Mono"})).Submit(func(string) { d.commit() })
	d.teamID = giode.Input.Text("ABCDE12345", fieldStyles.With(giode.Styles{FontFamily: "Go Mono"})).Submit(func(string) { d.commit() })
	d.github = giode.Input.Text("owner/repo", fieldStyles.With(giode.Styles{FontFamily: "Go Mono"})).Submit(func(string) { d.commit() })
	d.gitlab = giode.Input.Text("group/project", fieldStyles.With(giode.Styles{FontFamily: "Go Mono"})).Submit(func(string) { d.commit() })
	d.notes = giode.Input.Text("Anything worth remembering — who owns the account, where CI reads these…", fieldStyles).Lines(2, 5)
	d.cancel = newPillButton("Cancel", "", toneQuiet).large().handle(d.close)
	d.save = newPillButton("Create app", "check", tonePrimary).large().handle(d.commit)
	d.dialog = giode.Dialog(&d.isOpen, d.content, dialogPanel.With(giode.Styles{Width: 480})).Padding(giode.UniformInset(24))
	return d
}

func (d *appDialog) openNew() {
	d.editing = nil
	d.color = len(d.root.data.Apps) % len(accents)
	d.fill("", "", d.root.data.UsualTeamID(), "", "", "")
	d.save.set("Create app", "check")
	d.isOpen = true
	d.name.Focus()
}

func (d *appDialog) openEdit(a *vault.App) {
	d.editing = a
	d.color = a.Color
	d.fill(a.Name, a.BundleID, a.TeamID, a.Notes, a.GitHubRepo, a.GitLabProject)
	d.save.set("Save changes", "check")
	d.isOpen = true
	d.name.Focus()
}

func (d *appDialog) fill(name, bundle, team, notes, github, gitlab string) {
	d.github.SetText(github)
	d.gitlab.SetText(gitlab)
	d.err = ""
	d.name.SetText(name)
	d.bundleID.SetText(bundle)
	d.teamID.SetText(team)
	d.notes.SetText(notes)
}

func (d *appDialog) close() { d.isOpen = false }

// Layout lays the dialog out; it paints over the window while open.
func (d *appDialog) Layout(gtx layout.Context) layout.Dimensions { return d.dialog.Layout(gtx) }

func (d *appDialog) commit() {
	r := d.root
	name := strings.TrimSpace(d.name.Text())
	if name == "" {
		d.err = "Give the app a name."
		return
	}
	a := d.editing
	if a == nil {
		a = &vault.App{ID: vault.NewID(), Created: time.Now()}
		r.data.Apps = append(r.data.Apps, a)
	}
	a.Name = name
	a.BundleID = strings.TrimSpace(d.bundleID.Text())
	a.TeamID = strings.ToUpper(strings.TrimSpace(d.teamID.Text()))
	a.Notes = strings.TrimSpace(d.notes.Text())
	a.GitHubRepo = repoPath(d.github.Text(), "github.com/")
	a.GitLabProject = repoPath(d.gitlab.Text(), "gitlab.com/")
	a.Color = d.color
	if r.save() {
		r.selectApp(a.ID)
		d.close()
	}
}

func (d *appDialog) content() giode.Element {
	title, sub := "New app", "Everything you add is kept together under it."
	if d.editing != nil {
		title, sub = "Edit app", d.editing.Name
	}
	kids := []giode.Element{
		dialogHeader("package", accentFor(d.color).from, title, sub),
		formField("Name", d.name),
		giode.Row(giode.Styles{Width: -1, Gap: 12, Wrap: giode.WrapNoWrap},
			giode.Box(giode.Styles{FlexGrow: 3}, formField("Bundle ID", d.bundleID)),
			giode.Box(giode.Styles{FlexGrow: 2}, formField("Team ID", d.teamID)),
		),
		giode.Row(giode.Styles{Width: -1, Gap: 12, Wrap: giode.WrapNoWrap},
			giode.Box(giode.Styles{FlexGrow: 1}, formField("GitHub repository", d.github)),
			giode.Box(giode.Styles{FlexGrow: 1}, formField("GitLab project", d.gitlab)),
		),
		formField("Color", d.swatches()),
		formField("Notes", d.notes),
	}
	if d.err != "" {
		kids = append(kids, giode.Text(d.err, giode.Styles{Color: "theme.danger", FontSize: 12.5}))
	}
	kids = append(kids, giode.Row(giode.Styles{Width: -1, Justify: giode.JustifyEnd, Gap: 8, Margin: giode.Inset{Top: 4}}, d.cancel, d.save))
	return giode.Stack(giode.Styles{Gap: 16, Width: -1}, kids...)
}

func (d *appDialog) swatches() giode.Element {
	kids := make([]giode.Element, len(accents))
	for i := range accents {
		kids[i] = giode.Keyed(d, i, func() *giode.PressableElement {
			return giode.Pressable(func(s giode.PressState) giode.Element {
				ring := "transparent"
				if d.color == i {
					ring = "theme.text"
				} else if s.Hovered {
					ring = "theme.border"
				}
				return giode.Box(giode.Styles{Padding: giode.UniformInset(3), BorderRadius: 99, BorderWidth: 2, BorderColor: ring, Cursor: giode.CursorPointer},
					giode.Box(giode.Styles{Width: 24, Height: 24, BorderRadius: 12, BackgroundGradient: accents[i].gradient(135)}))
			}).OnPrimaryClick(func(giode.ClickEvent) { d.color = i })
		})
	}
	return giode.Row(giode.Styles{Gap: 6}, kids...)
}

// repoPath trims a pasted repository URL down to "owner/name".
func repoPath(s, host string) string {
	s = strings.TrimSpace(s)
	for _, p := range []string{"https://", "http://", "git@", host, strings.TrimSuffix(host, "/") + ":"} {
		s = strings.TrimPrefix(s, p)
	}
	return strings.Trim(strings.TrimSuffix(s, ".git"), "/")
}
