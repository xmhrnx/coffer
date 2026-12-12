//go:build demo

package platform

import (
	"context"
	"time"

	"github.com/xmhrnx/giode/v2"
)

// UnlockMethod names how the owner proves who they are.
func UnlockMethod() string { return "demo access" }

// Authenticate always passes: demo builds show the UI with sample data
// and never touch a real vault.
func Authenticate(ctx context.Context, _ *giode.App) error {
	select {
	case <-time.After(300 * time.Millisecond):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
