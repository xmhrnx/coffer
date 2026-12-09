//go:build !darwin && !demo

package platform

import (
	"context"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/biometric"
)

// UnlockMethod names how the owner proves who they are.
func UnlockMethod() string {
	if biometric.Available() != biometric.None {
		return "your fingerprint"
	}

	return "system authentication"
}

// Authenticate asks the system to confirm the device's owner with its
// biometric check (Windows Hello, fprintd). It blocks until the check
// ends.
func Authenticate(ctx context.Context, app *giode.App) error {
	return biometric.Authenticate(ctx, app, biometric.Options{
		Reason:        "unlock your signing vault",
		AllowPasscode: true,
	})
}
