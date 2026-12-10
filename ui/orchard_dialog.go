package ui

import (
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"coffer/internal/orchard"
	"coffer/internal/vault"

	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2"
)

type orchardOption struct {
	name   string
	id     string
	source string
	check  *giode.CheckboxElement
}

type orchardDialog struct {
	root                               *Root
	isOpen                             bool
	space                              *vault.Space
	app                                *vault.App
	dialog                             *giode.DialogElement
	options                            []orchardOption
	list                               *giode.ScrollElement
	repository                         *giode.InputElement
	closeButton, connect, copy, revoke *pillButton
	cancelInvite                       *pillButton
	invite                             string
	message                            string
	err                                string
}

func newOrchardDialog(r *Root) *orchardDialog {
	d := &orchardDialog{root: r}
	d.repository = giode.Input.Text("github.com/owner/repository", fieldStyles)
	d.closeButton = newPillButton("Done", "", toneQuiet).handle(d.close)
	d.connect = newPillButton("Create pairing code", "link", tonePrimary).handle(d.create)
	d.copy = newPillButton("Copy pairing code", "copy", tonePrimary).handle(d.copyInvitation)
	d.cancelInvite = newPillButton("Cancel pairing", "", toneQuiet).handle(d.cancelPairing)
	d.revoke = newPillButton("Disconnect Orchard", "", toneDanger).handle(d.disconnect)
	d.list = giode.Scroll(d.variables, giode.Styles{ScrollBar: giode.ScrollBar{Width: 5, ThumbColor: "theme.border"}})
	d.dialog = giode.Dialog(&d.isOpen, d.content, dialogPanel.With(giode.Styles{Width: 560})).Padding(giode.UniformInset(24))
	return d
}

func (d *orchardDialog) open(sp *vault.Space, a *vault.App) {
	d.space, d.app, d.isOpen = sp, a, true
	d.err, d.message, d.invite = "", "", ""
	repo, g, paired := d.root.orchard.grant(sp, a)
	if !paired {
		repo = orchardRepoDefault(sp, a)
	}
	d.repository.SetText(repo)
	d.options = nil
	for _, e := range sp.EffectiveSecrets(a) {
		if !e.Applies() {
			continue
		}
		check := giode.Input.Checkbox(e.Name, giode.Styles{FontFamily: monoFont})
		check.SetChecked(g.Allowed[e.Name] == e.ID)
		d.options = append(d.options, orchardOption{e.Name, e.ID, sp.DescribeSource(a, e.CISecret), check})
	}
	slices.SortFunc(d.options, func(a, b orchardOption) int { return strings.Compare(a.name, b.name) })
	d.list.ScrollTo(0)
	if p := d.root.orchard.pending; p != nil && time.Now().Before(p.expires) && p.grant.SpaceID == sp.ID && p.grant.AppID == a.ID {
		d.invite = d.root.orchard.server.Invitation(p.code, p.repository).Encode()
	}
}

func orchardRepoDefault(sp *vault.Space, a *vault.App) string {
	switch {
	case a.GitHubRepo != "":
		return "github.com/" + a.GitHubRepo
	case strings.Contains(a.GitLabProject, "/"):
		host := "gitlab.com"
		if u, err := url.Parse(sp.Accounts.GitLabURL); err == nil && u.Hostname() != "" {
			host = u.Host
			if (u.Scheme == "https" && u.Port() == "443") || (u.Scheme == "http" && u.Port() == "80") {
				host = u.Hostname()
			}
		}
		return host + "/" + a.GitLabProject
	default:
		return ""
	}
}

func (d *orchardDialog) close() {
	d.isOpen = false
	d.space, d.app, d.options = nil, nil, nil
	d.invite, d.message, d.err = "", "", ""
}

func (d *orchardDialog) Layout(gtx layout.Context) layout.Dimensions { return d.dialog.Layout(gtx) }

func (d *orchardDialog) create() {
	if !d.isOpen || d.app == nil {
		return
	}
	d.err = ""
	repo, err := orchard.Repository(d.repository.Text())
	if err != nil {
		d.err = err.Error()
		return
	}
	allowed := make(map[string]string)
	for _, option := range d.options {
		if option.check.Checked() {
			if len(option.name) > 255 || vault.ValidateSecretName(option.name) != nil {
				d.err = "Invalid variable: " + option.name
				return
			}
			allowed[option.name] = option.id
		}
	}
	invite, err := d.root.orchard.begin(d.space, d.app, repo, allowed)
	if err != nil {
		d.err = err.Error()
		return
	}
	d.invite = invite.Encode()
	d.repository.SetText(repo)
	d.message = "Paste the pairing code into Orchard on this computer within 3 minutes. It can only be used once."
	d.copyInvitation()
}

func (d *orchardDialog) copyInvitation() {
	p := d.root.orchard.pending
	if p == nil || !time.Now().Before(p.expires) || d.invite == "" ||
		d.root.orchard.server.Invitation(p.code, p.repository).Encode() != d.invite {
		d.invite = ""
		d.err = "This pairing code is no longer valid. Create a new one."
		return
	}
	d.root.clip.copy(d.invite, "Orchard pairing code")
}

func (d *orchardDialog) cancelPairing() {
	o := &d.root.orchard
	if p := o.pending; p != nil && o.server.Invitation(p.code, p.repository).Encode() == d.invite {
		if d.root.clip.last == d.invite {
			d.root.clip.clear()
		}
		o.pending = nil
		o.stopIfUnused()
	}
	d.invite = ""
	d.message = "Pairing code cancelled."
	d.err = ""
}

func (d *orchardDialog) disconnect() {
	if !d.isOpen || d.app == nil {
		return
	}
	sp, a := d.space, d.app
	d.root.confirm.ask("Disconnect Orchard?", "Orchard will no longer be able to fetch this app's values. Credentials it already received are not removed.", "Disconnect", func() {
		if d.root.orchard.revoke(sp, a) {
			d.invite = ""
			d.message = "Orchard disconnected."
		}
	})
}

func (d *orchardDialog) variables() giode.Element {
	var rows []giode.Element
	for _, o := range d.options {
		rows = append(rows, giode.Stack(giode.Styles{Width: -1, Gap: 2},
			o.check, giode.Text(o.source, mutedText)))
	}
	return giode.Stack(giode.Styles{Width: -1, Gap: 7}, rows...)
}

func (d *orchardDialog) state() string {
	repo, grant, paired := d.root.orchard.grant(d.space, d.app)
	if paired && d.root.orchard.server == nil && d.root.orchard.err != nil {
		return "Paired, but offline: " + d.root.orchard.err.Error()
	}
	if paired {
		return "Paired with " + repo + " · " + strconv.Itoa(len(grant.Allowed)) + " approved variables. A new pairing replaces this one."
	}
	return "Only the variables checked here will be shared with Orchard for this repository."
}
