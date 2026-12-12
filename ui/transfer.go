package ui

import (
	"runtime/debug"
	"strings"
	"unicode/utf8"

	"coffer/internal/vault"
	"coffer/ui/format"
)

func spaceSummary(sp *vault.Space) string {
	items := len(sp.Globals.Items)

	secrets := len(sp.Globals.Secrets)
	for _, a := range sp.Apps {
		items += len(a.Items)
		secrets += len(a.Secrets)
	}

	return format.Count(len(sp.Apps), "app") + " · " + format.Count(items, "item") + " · " + format.Count(secrets, "secret")
}

// releaseMemory returns unused heap pages after locking the vault or
// hashing an export passphrase (scrypt uses 128 MB). Run off the UI thread.
func releaseMemory() { debug.FreeOSMemory() }

// sentence capitalizes msg's first letter.
func sentence(msg string) string {
	if msg == "" {
		return msg
	}

	_, n := utf8.DecodeRuneInString(msg)
	return strings.ToUpper(msg[:n]) + msg[n:]
}
