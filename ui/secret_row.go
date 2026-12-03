package ui

import (
	"errors"
	"fmt"

	"github.com/xmhrnx/giode"

	"coffer/internal/vault"
)

// secretRow is one CI secret: its name, where its value comes from and
// buttons to copy either.
type secretRow struct {
	root   *Root
	app    *vault.App
	secret vault.Effective

	copyName  *iconButton
	copyValue *pillButton
	edit      *iconButton
	remove    *iconButton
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
	s.edit = newIconButton("pencil", "Edit secret").handle(func() { r.secretDlg.openEdit(s.app, s.secret.CISecret) })
	s.remove = newIconButton("trash", "Delete secret").dangerous().handle(func() {
		a, sec := s.app, s.secret.CISecret
		r.confirm.ask("Delete "+sec.Name+"?", "Only the mapping is removed from Coffer; repositories you pushed it to keep their copy.",
			"Delete", func() {
				giode.AfterLayout(func() {
					a.Secrets = removeSecret(a.Secrets, sec.ID)
					r.save()
				})
			})
	})
	return s
}

func removeSecret(list []*vault.CISecret, id string) []*vault.CISecret {
	for i, s := range list {
		if s.ID == id {
			return append(list[:i], list[i+1:]...)
		}
	}
	return list
}

// with points the row at e, for this frame.
func (s *secretRow) with(a *vault.App, e vault.Effective) giode.Element {
	s.app, s.secret = a, e
	r := s.root
	value, err := r.data.Resolve(a, e.CISecret)
	source := r.data.DescribeSource(a, e.CISecret)
	sourceColor := "theme.muted"
	perApp := map[vault.Source]string{vault.SourceBundleID: "bundle ID", vault.SourceTeamID: "team ID", vault.SourceProfile: "provisioning profile → base64"}[e.Source]
	if a.IsGlobals() && perApp != "" {
		source = "Each app's own " + perApp
	} else if errors.Is(err, vault.ErrNoProfile) {
		source, sourceColor = "No provisioning profile in this app", "theme.danger"
	} else if err != nil {
		source += " — " + err.Error()
		sourceColor = "theme.danger"
	}
	name := []giode.Element{giode.Text(e.Name, giode.Styles{Color: "theme.text", FontSize: 13, FontWeight: giode.FontWeightSemiBold,
		FontFamily: "Go Mono", TextOverflow: giode.TextOverflowEllipsis})}
	switch {
	case e.Overridden:
		name = append(name, tag("overridden", "theme.faint"))
	case e.Inherited:
		name = append(name, tag("global", "#A78BFA"))
	}
	actions := []giode.Element{s.copyName, s.copyValue.setDisabled(err != nil)}
	if !e.Inherited {
		actions = append(actions, s.edit, s.remove)
	}
	st := giode.Styles{Width: -1, Align: giode.AlignCenter, Gap: 14, Padding: giode.SymmetricInset(0, 10), Wrap: giode.WrapNoWrap}
	if e.Overridden {
		st.Opacity = 0.5
	}
	return giode.Row(st,
		giode.Stack(giode.Styles{FlexGrow: 1, Gap: 3},
			giode.Row(giode.Styles{Gap: 8, Align: giode.AlignCenter}, name...),
			giode.Text(source, giode.Styles{Color: sourceColor, FontSize: 12, TextOverflow: giode.TextOverflowEllipsis}),
		),
		giode.Text(preview(e.Source, value), giode.Styles{Color: "theme.faint", FontSize: 11.5, FontFamily: "Go Mono"}),
		giode.Row(giode.Styles{Gap: 4, Align: giode.AlignCenter}, actions...),
	)
}

// preview hints at a value without showing it.
func preview(src vault.Source, v string) string {
	switch {
	case v == "":
		return ""
	case src == vault.SourceBundleID || src == vault.SourceTeamID || src == vault.SourceKeyID:
		return v
	case src == vault.SourceBase64 || src == vault.SourceProfile:
		return fmt.Sprintf("%.1f KB", float64(len(v))/1024)
	}
	return "••••••••"
}

func tag(text, color string) giode.Element {
	return giode.Box(giode.Styles{Padding: giode.SymmetricInset(6, 1), BorderRadius: 5, Background: giode.Mix(color, "theme.surface", 0.16)},
		giode.Text(text, giode.Styles{Color: color, FontSize: 10, FontWeight: giode.FontWeightSemiBold, LetterSpacing: 0.6,
			TextTransform: giode.TextTransformUppercase}))
}
