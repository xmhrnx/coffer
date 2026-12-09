//go:build darwin && !demo

package platform

import (
	"context"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/biometric"
)

// UnlockMethod names how the owner proves who they are.
func UnlockMethod() string {
	if biometric.Available() == biometric.Fingerprint {
		return "Touch ID"
	}
	return "your Mac password"
}

// Authenticate asks the system to confirm the Mac's owner: Touch ID,
// with the login password as the fallback (and the only way on Macs
// without a sensor). It blocks until the prompt closes.
func Authenticate(ctx context.Context, app *giode.App) error {
	return biometric.Authenticate(ctx, app, biometric.Options{
		Reason:        "unlock your signing vault",
		AllowPasscode: true,
	})
}
