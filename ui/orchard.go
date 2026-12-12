package ui

import (
	"context"
	"time"

	"coffer/internal/orchard"
	"coffer/internal/vault"
)

// orchardLink keeps pairing and vault access on Giode's UI goroutine.
type orchardLink struct {
	root    *Root
	server  *orchard.Server
	pending *orchardPending
	imports map[string]keystoreImport
	expiry  *time.Timer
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
	o.scheduleExpiry()
	if o.server != nil {
		o.server.Close()
		o.server = nil
	}
	o.err = nil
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
