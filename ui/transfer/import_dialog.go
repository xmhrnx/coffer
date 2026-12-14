package transfer

import (
	"coffer/internal/vault"

	"github.com/xmhrnx/giode/v2"
)

type ImportProps struct {
	Vault                    *vault.Data
	Spaces                   []*vault.Space
	Picked                   bool
	Pick, Pass, Cancel, Next giode.Element
	Err                      string
}
