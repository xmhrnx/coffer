//go:build !darwin

package keychain

import "context"

// Install needs macOS; elsewhere it reports ErrNotSupported.
func Install(_ context.Context, _ Request, report func(Step)) error {
	report(Step{Title: "Install on this computer", Err: ErrNotSupported})
	return ErrNotSupported
}

// Supported reports whether Install can run here.
func Supported() bool { return false }
