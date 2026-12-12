package ui

import (
	"coffer/internal/vault"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/xmhrnx/giode/v2"
)

// secretRow is one CI secret: its name, where its value comes from and
// buttons to copy either.
type secretRow struct {
	root   *Root
	app    *vault.App
	secret vault.Effective

	copyName   *iconButton
	copyValue  *pillButton
	edit       *iconButton
	profile    *pillButton
	remove     *iconButton
	push       *iconButton
	include    *giode.SwitchElement // inherited globals: whether the app gets it
	includeTip *giode.TooltipElement
}

func newSecretRow(r *Root) *secretRow {
	s := &secretRow{root: r}
	s.copyName = newIconButton("copy", "Copy name").handle(func() { r.clip.copyPlain(s.secret.Name) })
	s.copyValue = newPillButton("Copy value", "braces", toneQuiet).handle(func() {
		v, err := r.data.Resolve(s.app, s.secret.CISecret)
		if err != nil {
			r.toasts.Show(giode.ToastWarning, s.secret.Name+" has "+err.Error())
			return
		}

		r.clip.copy(v, s.secret.Name)
	})
	s.profile = newPillButton("Choose profile", "profile", toneQuiet).handle(func() {
		r.profileDlg.open(s.app, s.secret.CISecret)
	})
	s.include = giode.Input.Switch("").OnChange(func(on bool) {
		a, id := s.app, s.secret.ID

		giode.AfterLayout(func() {
			before := a.SkipsGlobal(id)
			a.SetSkipsGlobal(id, !on)
			if !r.save() {
				a.SetSkipsGlobal(id, before)
			} else if on {
				r.promptForProfile(a)
			}
		})
	})
	s.includeTip = giode.Tooltip(s.include, "", giode.Styles{FontSize: 12})
	s.push = newIconButton("cloud-upload", "Push").handle(func() { r.pushSecret(s.app, s.secret.CISecret) })
	s.edit = newIconButton("pencil", "Edit secret").handle(func() {
		if s.secret.Inherited {
			r.secretDlg.openOverride(s.app, s.secret.CISecret)
		} else {
			r.secretDlg.openEdit(s.app, s.secret.CISecret)
		}
	})

	s.remove = newIconButton("trash", "Delete secret").dangerous().handle(func() {
		a, sec := s.app, s.secret.CISecret
		r.confirm.ask("Delete "+sec.Name+"?", "Only the mapping is removed from Coffer; repositories you pushed it to keep their copy.",
			"Delete", func() {
				giode.AfterLayout(func() {
					r.deleteSecret(a, sec.ID)
				})
			})
	})

	return s
}

func removeSecret(list []*vault.CISecret, id string) []*vault.CISecret {
	for i, s := range list {
		if s.ID == id {
			return slices.Delete(list, i, i+1)
		}
	}

	return list
}

// with points the row at e, for this frame.
func (s *secretRow) with(a *vault.App, e vault.Effective) giode.Element {
	s.app, s.secret = a, e
	r := s.root
	value, encodedSize, err := r.data.ResolvePreview(a, e.CISecret)
	source := r.data.DescribeSource(a, e.CISecret)
	sourceColor := "theme.muted"

	perApp := map[vault.Source]string{vault.SourceBundleID: "bundle ID", vault.SourceTeamID: "team ID", vault.SourceProfile: "provisioning profile → base64"}[e.Source]
	switch {
	case a.IsGlobals() && perApp != "":
		source = "Each app's own " + perApp
	case errors.Is(err, vault.ErrNoProfile):
		source, sourceColor = "No provisioning profile in this app", "theme.danger"
	case err != nil:
		source += " — " + err.Error()
		sourceColor = "theme.danger"
	}

	if e.Skipped {
		source, sourceColor = r.data.DescribeSource(a, e.CISecret), "theme.muted"
	}

	name := []giode.Element{giode.Text(e.Name, giode.Styles{
		Color: "theme.text", FontSize: 13, FontWeight: giode.FontWeightSemiBold,
		FontFamily: monoFont, TextOverflow: giode.TextOverflowEllipsis,
	})}
	switch {
	case e.Overridden:
		name = append(name, tag("overridden", "theme.faint"))
	case e.Skipped:
		name = append(name, tag("global", "#A78BFA"), tag("left out", "theme.faint"))
	case e.Inherited:
		name = append(name, tag("global", "#A78BFA"))
	}

	actions := []giode.Element{s.copyName, s.copyValue.setDisabled(err != nil)}
	if !a.IsGlobals() && e.Applies() && e.Source == vault.SourceProfile {
		label := "Change profile"
		if err != nil {
			label = "Choose profile"
			if len(a.ProvisioningProfiles()) == 1 {
				label = "Confirm profile"
			}
		}
		actions = append(actions, s.profile.set(label, "profile"))
	}
	if tip := s.pushTip(a, e, err); tip != "" {
		actions = append(actions, s.push)
	}

	switch {
	case !e.Inherited:
		s.edit.SetContent("Edit secret")
		actions = append(actions, s.edit, s.remove)
	case !e.Overridden:
		if e.Applies() {
			s.edit.SetContent("Edit value for this app only")
			actions = append(actions, s.edit)
		}
		s.include.SetChecked(!e.Skipped)

		tip := "Leave out of " + a.Name
		if e.Skipped {
			tip = "Give " + a.Name + " this global"
		}

		s.includeTip.SetContent(tip)
		actions = append(actions, giode.Box(giode.Styles{Padding: giode.Inset{Left: 6}}, s.includeTip))
	}

	st := giode.Styles{Width: -1, Align: giode.AlignCenter, Gap: 14, Padding: giode.SymmetricInset(0, 10), Wrap: giode.WrapNoWrap}
	if !e.Applies() {
		st.Opacity = 0.5
	}

	return giode.Row(st,
		giode.Stack(giode.Styles{FlexGrow: 1, Gap: 3},
			giode.Row(giode.Styles{Gap: 8, Align: giode.AlignCenter}, name...),
			giode.Text(source, giode.Styles{Color: sourceColor, FontSize: 12, TextOverflow: giode.TextOverflowEllipsis}),
		),
		giode.Text(preview(e.Source, value, encodedSize), giode.Styles{Color: "theme.faint", FontSize: 11.5, FontFamily: monoFont}),
		giode.Row(giode.Styles{Gap: 4, Align: giode.AlignCenter}, actions...),
	)
}

// pushTip names where the row's push button sends the secret, or is ""
// when there's nowhere to push it.
func (s *secretRow) pushTip(a *vault.App, e vault.Effective, err error) string {
	r := s.root

	if !e.Applies() {
		return ""
	}

	tip := ""

	switch {
	case a.IsGlobals():
		n := 0

		for _, app := range r.data.Apps {
			if (app.GitHubRepo != "" || app.GitLabProject != "") && !app.SkipsGlobal(e.ID) {
				n++
			}
		}

		if n == 0 {
			return ""
		}

		tip = "Push to every linked app that gets it"
	case err != nil || len(r.data.PendingProfileSecrets(a)) != 0:
		return ""
	default:
		var repos []string

		for _, repo := range []string{a.GitHubRepo, a.GitLabProject} {
			if repo != "" {
				repos = append(repos, repo)
			}
		}

		if len(repos) == 0 {
			return ""
		}

		tip = "Push only this to " + strings.Join(repos, " and ")
	}

	if r.pushingSecret[secretKey(a, e.CISecret)] {
		s.push.setIcon("clock").SetContent("Pushing…")
	} else {
		s.push.setIcon("cloud-upload").SetContent(tip)
	}

	return tip
}

// preview hints at a value without showing it.
func preview(src vault.Source, v string, encodedSize int) string {
	switch {
	case encodedSize > 0:
		return fmt.Sprintf("%.1f KB", float64(encodedSize)/1024)
	case v == "":
		return ""
	case src == vault.SourceBundleID || src == vault.SourceTeamID || src == vault.SourceKeyID:
		return v
	}

	return "••••••••"
}

func tag(text, color string) giode.Element {
	return giode.Box(giode.Styles{Padding: giode.SymmetricInset(6, 1), BorderRadius: 5, Background: giode.Mix(color, "theme.surface", 0.16)},
		giode.Text(text, giode.Styles{
			Color: color, FontSize: 10, FontWeight: giode.FontWeightSemiBold, LetterSpacing: 0.6,
			TextTransform: giode.TextTransformUppercase,
		}))
}

// deleteSecret removes the mapping and its per-app choices together.
func (r *Root) deleteSecret(owner *vault.App, id string) {
	apps := []*vault.App{owner}
	if owner.IsGlobals() {
		apps = append(apps, r.data.Apps...)
	}
	before := slices.Clone(owner.Secrets)
	owner.Secrets = removeSecret(owner.Secrets, id)
	type choice struct {
		skipped bool
		profile string
	}
	old := make([]choice, len(apps))
	for i, a := range apps {
		old[i] = choice{a.SkipsGlobal(id), a.SecretProfiles[id]}
		a.SetSecretProfile(id, "")
		if owner.IsGlobals() {
			a.SetSkipsGlobal(id, false)
		}
	}
	if !r.save() {
		owner.Secrets = before
		for i, a := range apps {
			a.SetSecretProfile(id, old[i].profile)
			if owner.IsGlobals() {
				a.SetSkipsGlobal(id, old[i].skipped)
			}
		}
	}
}
