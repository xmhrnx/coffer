package ui

import (
	"context"
	"time"
)

// runGuard ties background work to the dialog that started it. begin
// starts a run, cancelling the one before; stop cancels it. A result
// lands only if current still holds for its run, so work finishing
// after the dialog closed, or reopened for something else, is dropped.
// All of it runs on the UI goroutine.
type runGuard struct {
	gen    int
	cancel context.CancelFunc
}

func (g *runGuard) begin(parent context.Context) (context.Context, int) {
	g.stop()

	ctx, cancel := context.WithCancel(parent)
	g.cancel = cancel

	return ctx, g.gen
}

func (g *runGuard) stop() {
	g.gen++
	if g.cancel != nil {
		g.cancel()
		g.cancel = nil
	}
}

func (g *runGuard) current(run int) bool { return run == g.gen }

// startSession gives work started while the vault is open a context
// that locking it cancels.
func (r *Root) startSession() {
	r.session, r.endSession = context.WithCancel(context.Background())
}

// background returns a context for work that uses the vault's
// contents, ended by locking or after timeout.
func (r *Root) background(timeout time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(r.session, timeout)
}
