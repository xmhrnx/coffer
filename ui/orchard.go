package ui

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"time"

	"coffer/internal/orchard"
	"coffer/internal/vault"

	"github.com/xmhrnx/giode/v2"
)

type orchardPending struct {
	code    string
	expires time.Time
}

// orchardLink keeps pairing and vault access on Giode's UI goroutine.
type orchardLink struct {
	root    *Root
	server  *orchard.Server
	pending *orchardPending
	imports map[string]keystoreImport
	err     error
}

func (o *orchardLink) paired() bool {
	return o.root.all != nil && o.root.all.Orchard.Paired()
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
	o.imports = nil
	if o.server != nil {
		o.server.Close()
		o.server = nil
	}
	o.err = nil
}

func (o *orchardLink) begin() (orchard.Invitation, error) {
	r := o.root
	if r.all == nil {
		return orchard.Invitation{}, orchard.ErrBusy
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
	if err := o.start(); err != nil {
		return orchard.Invitation{}, err
	}
	code := orchard.NewToken()
	o.pending = &orchardPending{code: code, expires: time.Now().Add(orchard.InviteTTL)}
	return o.server.Invitation(code), nil
}

func (o *orchardLink) activeInvite() string {
	if p := o.pending; p != nil && o.server != nil && time.Now().Before(p.expires) {
		return o.server.Invitation(p.code).Encode()
	}
	return ""
}

func (o *orchardLink) cancelInvite() {
	if p := o.pending; p != nil && o.server != nil && o.root.clip.last == o.server.Invitation(p.code).Encode() {
		o.root.clip.clear()
	}
	o.pending = nil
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
		invite := o.activeInvite()
		result, err := o.completePair(code)
		if err == nil {
			if o.root.clip.last == invite {
				o.root.clip.clear()
			}
			o.root.orchardDlg.message = "Orchard is connected and can find your apps automatically."
			o.root.toasts.Show(giode.ToastSuccess, "Orchard connected")
		}
		return result, err
	})
}

func (o *orchardLink) completePair(code string) (orchard.PairResponse, error) {
	p := o.pending
	if p == nil || !time.Now().Before(p.expires) || subtle.ConstantTimeCompare([]byte(code), []byte(p.code)) != 1 {
		return orchard.PairResponse{}, orchard.ErrInvite
	}
	token := orchard.NewToken()
	digest := sha256.Sum256([]byte(token))
	settings := o.root.all.Orchard
	old, oldWrites := settings.Digest, settings.Writes
	settings.Digest, settings.Writes = &digest, true
	if !o.root.save() {
		settings.Digest, settings.Writes = old, oldWrites
		return orchard.PairResponse{}, orchard.ErrBusy
	}
	o.pending = nil
	o.imports = nil
	return orchard.PairResponse{Token: token}, nil
}

func (o *orchardLink) Lookup(ctx context.Context, token string, project vault.OrchardProject) (vault.OrchardLookup, error) {
	return onOrchardUI(ctx, o, func() (vault.OrchardLookup, error) {
		return o.root.all.LookupOrchard(token, project)
	})
}

func (o *orchardLink) Values(ctx context.Context, token string, req orchard.ValuesRequest) (vault.OrchardBundle, error) {
	return onOrchardUI(ctx, o, func() (vault.OrchardBundle, error) {
		return o.root.all.OrchardValues(token, req.OrchardProject, req.Names, req.Assets)
	})
}

func (o *orchardLink) revoke() bool {
	if o.paired() {
		s := o.root.all.Orchard
		old, oldWrites := s.Digest, s.Writes
		s.Digest, s.Writes = nil, false
		if !o.root.save() {
			s.Digest, s.Writes = old, oldWrites
			return false
		}
	}
	o.cancelInvite()
	o.stop()
	return true
}
