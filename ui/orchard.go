package ui

import (
	"context"
	"time"

	"coffer/internal/orchard"
	"coffer/internal/vault"
)

// orchardLink keeps vault access on Giode's UI goroutine.
type orchardLink struct {
	root    *Root
	server  *orchard.Server
	imports map[string]keystoreImport
	expiry  *time.Timer
	err     error
}

func (o *orchardLink) start() error {
	if o.server != nil {
		return nil
	}
	if o.root.all == nil || o.root.all.OrchardDisabled {
		return orchard.ErrBusy
	}
	o.server, o.err = orchard.Start(o.root.session, o)
	return o.err
}

func (o *orchardLink) stop() {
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
		if ctx.Err() != nil || o.root.all == nil || o.root.all.OrchardDisabled || o.server == nil {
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

func (o *orchardLink) Lookup(ctx context.Context, project vault.OrchardProject) (vault.OrchardLookup, error) {
	return onOrchardUI(ctx, o, func() (vault.OrchardLookup, error) {
		return o.root.all.LookupOrchard(project)
	})
}

func (o *orchardLink) Values(ctx context.Context, req orchard.ValuesRequest) (vault.OrchardBundle, error) {
	return onOrchardUI(ctx, o, func() (vault.OrchardBundle, error) {
		return o.root.all.OrchardValues(req.OrchardProject, req.Names, req.Assets)
	})
}
