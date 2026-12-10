package ui

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"slices"
	"time"

	"coffer/internal/orchard"
	"coffer/internal/vault"

	"github.com/xmhrnx/giode/v2"
)

type orchardPending struct {
	code       string
	expires    time.Time
	repository string
	grant      vault.OrchardGrant
	space      *vault.Space
	app        *vault.App
}

// orchardLink keeps pairing and vault access on Giode's UI goroutine.
type orchardLink struct {
	root    *Root
	server  *orchard.Server
	pending *orchardPending
	err     error
}

func (o *orchardLink) start() error {
	if o.server != nil {
		return nil
	}
	if o.root.all == nil || o.root.all.Orchard == nil {
		return orchard.ErrBusy
	}
	o.server, o.err = orchard.Start(o.root.session, o.root.all.Orchard, o)
	return o.err
}

func (o *orchardLink) stop() {
	o.pending = nil
	if o.server != nil {
		o.server.Close()
		o.server = nil
	}
	o.err = nil
}

func (o *orchardLink) begin(sp *vault.Space, a *vault.App, repo string, allowed map[string]string) (orchard.Invitation, error) {
	r := o.root
	if r.all == nil || r.all.FindSpace(sp.ID) != sp || sp.FindApp(a.ID) != a || a.IsGlobals() {
		return orchard.Invitation{}, orchard.ErrBusy
	}
	if len(allowed) == 0 || len(allowed) > vault.MaxOrchardValues {
		return orchard.Invitation{}, errors.New("choose between 1 and 32 CI variables")
	}
	if r.all.Orchard == nil {
		s, err := orchard.NewIdentity()
		if err != nil {
			return orchard.Invitation{}, err
		}
		r.all.Orchard = s
		if !r.save() {
			r.all.Orchard = nil
			return orchard.Invitation{}, errors.New("could not save the local connection identity")
		}
	}
	grant := vault.OrchardGrant{SpaceID: sp.ID, AppID: a.ID, Allowed: allowed}
	if err := o.validateGrant(repo, grant); err != nil {
		return orchard.Invitation{}, err
	}
	if err := o.start(); err != nil {
		return orchard.Invitation{}, err
	}
	code := orchard.NewToken()
	o.pending = &orchardPending{code: code, expires: time.Now().Add(orchard.InviteTTL), repository: repo, grant: grant, space: sp, app: a}
	return o.server.Invitation(code, repo), nil
}

func (o *orchardLink) validateGrant(repo string, grant vault.OrchardGrant) error {
	data := o.root.all
	if g, ok := data.Orchard.Grants[repo]; ok && (g.SpaceID != grant.SpaceID || g.AppID != grant.AppID) {
		if sp := data.FindSpace(g.SpaceID); sp != nil && sp.FindApp(g.AppID) != nil {
			return errors.New("this repository is already paired to another app")
		}
	}
	sp := data.FindSpace(grant.SpaceID)
	if sp == nil {
		return orchard.ErrInvite
	}
	a := sp.FindApp(grant.AppID)
	if a == nil || a.IsGlobals() {
		return orchard.ErrInvite
	}
	valid := make(map[string]string, len(grant.Allowed))
	for _, e := range sp.EffectiveSecrets(a) {
		if e.Applies() {
			valid[e.Name] = e.ID
		}
	}
	for name, id := range grant.Allowed {
		if id == "" || valid[name] != id {
			return errors.New("the app's CI mappings changed; choose them again")
		}
	}
	return nil
}

func onOrchardUI[T any](ctx context.Context, o *orchardLink, fn func() (T, error)) (T, error) {
	type reply struct {
		value T
		err   error
	}
	ch := make(chan reply, 1)
	o.root.app.Post(func() {
		if ctx.Err() != nil || o.root.all == nil || o.server == nil {
			ch <- reply{err: orchard.ErrBusy}
			return
		}
		v, err := fn()
		ch <- reply{v, err}
	})
	select {
	case r := <-ch:
		return r.value, r.err
	case <-ctx.Done():
		var zero T
		return zero, orchard.ErrBusy
	}
}

func (o *orchardLink) Pair(ctx context.Context, code string) (orchard.PairResponse, error) {
	return onOrchardUI(ctx, o, func() (orchard.PairResponse, error) {
		p := o.pending
		result, err := o.completePair(code)
		if err == nil {
			o.pairCompleted(p)
		}
		return result, err
	})
}

func (o *orchardLink) completePair(code string) (orchard.PairResponse, error) {
	p := o.pending
	if p == nil || !time.Now().Before(p.expires) || subtle.ConstantTimeCompare([]byte(code), []byte(p.code)) != 1 {
		return orchard.PairResponse{}, orchard.ErrInvite
	}
	if o.root.all.FindSpace(p.grant.SpaceID) != p.space || p.space.FindApp(p.grant.AppID) != p.app {
		o.pending = nil
		return orchard.PairResponse{}, orchard.ErrInvite
	}
	if err := o.validateGrant(p.repository, p.grant); err != nil {
		o.pending = nil
		return orchard.PairResponse{}, orchard.ErrInvite
	}

	token := orchard.NewToken()
	p.grant.Digest = sha256.Sum256([]byte(token))
	settings := o.root.all.Orchard
	old := settings.Grants
	settings.Grants = make(map[string]vault.OrchardGrant, len(old)+1)
	for repo, grant := range old {
		if grant.SpaceID != p.grant.SpaceID || grant.AppID != p.grant.AppID {
			settings.Grants[repo] = grant
		}
	}
	settings.Grants[p.repository] = p.grant
	if !o.root.save() {
		settings.Grants = old
		return orchard.PairResponse{}, orchard.ErrBusy
	}
	o.pending = nil

	names := make([]string, 0, len(p.grant.Allowed))
	for name := range p.grant.Allowed {
		names = append(names, name)
	}
	slices.Sort(names)
	return orchard.PairResponse{Repository: p.repository, Token: token, Names: names}, nil
}

func (o *orchardLink) pairCompleted(p *orchardPending) {
	r := o.root
	if r.clip.last == o.server.Invitation(p.code, p.repository).Encode() {
		r.clip.clear()
	}
	if d := r.orchardDlg; d.isOpen && d.app == p.app && d.space == p.space {
		d.invite = ""
		d.message = "Paired. Orchard can now request the approved values."
	}
	r.toasts.Show(giode.ToastSuccess, "Paired Orchard with "+p.repository)
}

func (o *orchardLink) Values(ctx context.Context, token string, req orchard.ValuesRequest) (vault.OrchardBundle, error) {
	return onOrchardUI(ctx, o, func() (vault.OrchardBundle, error) {
		return o.root.all.OrchardValues(req.Repository, token, req.Names)
	})
}

func (o *orchardLink) grant(sp *vault.Space, a *vault.App) (string, vault.OrchardGrant, bool) {
	if o.root.all != nil && o.root.all.Orchard != nil {
		for repo, g := range o.root.all.Orchard.Grants {
			if g.AppID == a.ID && g.SpaceID == sp.ID {
				return repo, g, true
			}
		}
	}
	return "", vault.OrchardGrant{}, false
}

func (o *orchardLink) revoke(sp *vault.Space, a *vault.App) bool {
	repo, g, ok := o.grant(sp, a)
	if ok {
		delete(o.root.all.Orchard.Grants, repo)
		if !o.root.save() {
			o.root.all.Orchard.Grants[repo] = g
			return false
		}
	}
	if p := o.pending; p != nil && p.grant.SpaceID == sp.ID && p.grant.AppID == a.ID {
		o.pending = nil
	}
	o.stopIfUnused()
	return true
}

func (o *orchardLink) stopIfUnused() {
	if o.pending == nil && o.root.all != nil && o.root.all.Orchard != nil && len(o.root.all.Orchard.Grants) == 0 {
		o.stop()
	}
}
