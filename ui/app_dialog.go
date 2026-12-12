package ui

import (
	"strings"
	"time"

	"coffer/internal/vault"
	"coffer/ui/controls"
	"coffer/ui/detail"
	"coffer/ui/theme"

	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2"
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
	cancel   *controls.Pill
	save     *controls.Pill
}

func newAppDialog(r *Root) *appDialog {
	d := &appDialog{root: r}
	d.name = giode.Input.Text("Driftwood", theme.Field).Submit(func(string) { d.commit() })
	d.bundleID = giode.Input.Text("com.example.app", theme.Field.With(giode.Styles{FontFamily: theme.MonoFont})).Submit(func(string) { d.commit() })
	d.teamID = giode.Input.Text("ABCDE12345", theme.Field.With(giode.Styles{FontFamily: theme.MonoFont})).Submit(func(string) { d.commit() })
	d.github = giode.Input.Text("owner/repo", theme.Field.With(giode.Styles{FontFamily: theme.MonoFont})).Submit(func(string) { d.commit() })
	d.gitlab = giode.Input.Text("group/project", theme.Field.With(giode.Styles{FontFamily: theme.MonoFont})).Submit(func(string) { d.commit() })
	d.notes = giode.Input.Text("Anything worth remembering — who owns the account, where CI reads these…", theme.Field).Lines(2, 5)
	d.cancel = controls.NewPill("Cancel", "", controls.Quiet).Large().Handle(d.close)
	d.save = controls.NewPill("Create app", "check", controls.Primary).Large().Handle(d.commit)
	d.dialog = giode.Dialog(&d.isOpen, d.content, theme.DialogPanel.With(giode.Styles{Width: 480})).Padding(giode.UniformInset(24))

	return d
}

func (d *appDialog) openNew() {
	d.editing = nil
	d.color = len(d.root.data.Apps) % len(theme.Accents)
	d.fill("", "", d.root.data.UsualTeamID(), "", "", "")
	d.save.Set("Create app", "check")
	d.isOpen = true
	d.name.Focus()
}

func (d *appDialog) openEdit(a *vault.App) {
	d.editing = a
	d.color = a.Color
	d.fill(a.Name, a.BundleID, a.TeamID, a.Notes, a.GitHubRepo, a.GitLabProject)
	d.save.Set("Save changes", "check")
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
	created := a == nil
	if a == nil {
		a = &vault.App{ID: vault.NewID(), Created: time.Now()}
		r.data.Apps = append(r.data.Apps, a)
	}

	before := *a
	a.Name = name
	a.BundleID = strings.TrimSpace(d.bundleID.Text())
	a.TeamID = strings.ToUpper(strings.TrimSpace(d.teamID.Text()))
	a.Notes = strings.TrimSpace(d.notes.Text())
	a.GitHubRepo = repoPath(d.github.Text(), "github.com/")
	a.GitLabProject = repoPath(d.gitlab.Text(), "gitlab.com/")

	a.Color = d.color
	if !r.save() {
		if created {
			r.data.RemoveApp(a.ID)
		} else {
			*a = before
		}
		return
	}
	r.selectApp(a.ID)
	d.close()
	if created && len(r.data.PendingProfileSecrets(a)) > 0 {
		r.toasts.Show(giode.ToastInfo, "Add and confirm a provisioning profile under CI secrets before pushing")
	}
}

// repoPath trims a pasted repository URL down to "owner/name".
func repoPath(s, host string) string {
	s = strings.TrimSpace(s)
	for _, p := range []string{"https://", "http://", "git@", host, strings.TrimSuffix(host, "/") + ":"} {
		s = strings.TrimPrefix(s, p)
	}

	return strings.Trim(strings.TrimSuffix(s, ".git"), "/")
}

func (d *appDialog) content() giode.Element {

	return detail.Editor{
		Editing:  d.editing,
		Color:    d.color,
		Name:     d.name,
		BundleID: d.bundleID,
		TeamID:   d.teamID,
		GitHub:   d.github,
		GitLab:   d.gitlab,
		Notes:    d.notes,
		Swatches: controls.Swatches(d, &d.color),
		Cancel:   d.cancel,
		Save:     d.save,
		Err:      d.err,
	}.View()
}
