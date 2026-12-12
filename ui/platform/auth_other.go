//go:build !darwin && !demo

package platform

import (
	"context"
	"runtime"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/biometric"
)

// UnlockMethod names how the owner proves who they are.
func UnlockMethod() string {
	if runtime.GOOS == "windows" {
		return "Windows Hello"
	}
	if runtime.GOOS == "linux" {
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
