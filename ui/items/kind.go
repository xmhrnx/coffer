package items

import (
	"coffer/internal/vault"
)

// kindStyle is how an item kind is labelled and colored.
type kindStyle struct {
	Label string
	Icon  string
	Color string
}

var Kinds = map[vault.Kind]kindStyle{
	vault.KindProfile:     {"Provisioning profile", "profile", "#818CF8"},
	vault.KindP12:         {"Certificate + private key", "certificate", "#F5B544"},
	vault.KindCertificate: {"Certificate only, no private key", "certificate", "#2DD4BF"},
	vault.KindAPIKey:      {"App Store Connect key", "key", "#F472B6"},
	vault.KindSecret:      {"Password", "secret", "#38BDF8"},
	vault.KindFile:        {"File", "file", "#94A3B8"},
}
