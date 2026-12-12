package vault

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/scrypt"
)

// An export file carries profiles from one Coffer to another, sealed
// with a passphrase instead of a Keychain key:
//
//	magic | logN (1 byte) | salt (16) | nonce (12) | AES-256-GCM(JSON)
//
// with everything before the ciphertext as additional data.
const (
	exportMagic = "COFFEREXPORT1\n"
	// ExportExt is an export file's extension.
	ExportExt = ".cofferexport"
	saltSize  = 16
)

// exportLogN is scrypt's cost, as log2(N); tests lower it.
var exportLogN byte = 17

// maxExportLogN caps the cost a file may ask for: scrypt needs 1 KiB
// times N of memory before the passphrase is checked, so 2^18 is 256 MiB.
const maxExportLogN = 18

// MinPassphrase is the shortest passphrase an export takes.
const MinPassphrase = 8

// Errors reading an export.
var (
	ErrNotExport       = errors.New("this isn't a Coffer export file")
	ErrWrongPassphrase = errors.New("the passphrase is wrong, or the file is damaged")
)

type exportFile struct {
	Version  int       `json:"version"`
	Exported time.Time `json:"exported"`
	Profiles []*Space  `json:"profiles"`
}

// EncodeExport turns profiles into an export's plain contents. It reads
// the profiles, so call it where they're not being changed; SealExport
// can then run anywhere.
func EncodeExport(spaces []*Space) ([]byte, error) {
	b, err := json.Marshal(exportFile{Version: DataVersion, Exported: time.Now(), Profiles: spaces})
	if err != nil {
		return nil, fmt.Errorf("encode export: %w", err)
	}

	return b, nil
}

// SealExport encrypts plain, from EncodeExport, with passphrase.
func SealExport(plain []byte, passphrase string) ([]byte, error) {
	if utf8.RuneCountInString(passphrase) < MinPassphrase {
		return nil, fmt.Errorf("use a passphrase of at least %d characters", MinPassphrase)
	}

	head := make([]byte, 0, len(exportMagic)+1+saltSize)
	head = append(head, exportMagic...)
	head = append(head, exportLogN)

	salt := make([]byte, saltSize)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}

	head = append(head, salt...)

	key, err := exportKey(passphrase, salt, exportLogN)
	if err != nil {
		return nil, err
	}

	gcm, err := newGCM(key)
	clear(key)

	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}

	out := append(append([]byte{}, head...), nonce...)

	return gcm.Seal(out, nonce, plain, head), nil
}

// OpenExport decrypts an export file and returns its profiles.
func OpenExport(file []byte, passphrase string) ([]*Space, error) {
	headLen := len(exportMagic) + 1 + saltSize
	if len(file) < headLen || string(file[:len(exportMagic)]) != exportMagic {
		return nil, ErrNotExport
	}

	head := file[:headLen]

	logN := head[len(exportMagic)]
	if logN < 10 || logN > maxExportLogN {
		return nil, ErrNotExport
	}

	key, err := exportKey(passphrase, head[len(exportMagic)+1:], logN)
	if err != nil {
		return nil, err
	}

	gcm, err := newGCM(key)
	clear(key)

	if err != nil {
		return nil, err
	}

	body := file[headLen:]
	if len(body) < gcm.NonceSize() {
		return nil, ErrNotExport
	}

	plain, err := gcm.Open(nil, body[:gcm.NonceSize()], body[gcm.NonceSize():], head)
	if err != nil {
		return nil, ErrWrongPassphrase
	}
	defer clear(plain)

	var f exportFile
	if err := json.Unmarshal(plain, &f); err != nil {
		return nil, fmt.Errorf("decode export: %w", err)
	}

	if f.Version > DataVersion {
		return nil, errors.New("this export comes from a newer Coffer; update Coffer to import it")
	}

	spaces := slices.DeleteFunc(f.Profiles, func(sp *Space) bool { return sp == nil })
	if len(spaces) == 0 {
		return nil, errors.New("the export holds no profiles")
	}

	seen := make(map[string]bool, len(spaces))
	for _, sp := range spaces {
		sp.Normalize()
		if seen[sp.ID] {
			return nil, errors.New("the export contains duplicate profile IDs")
		}
		seen[sp.ID] = true
	}

	return spaces, nil
}

func exportKey(passphrase string, salt []byte, logN byte) ([]byte, error) {
	return scrypt.Key([]byte(passphrase), salt, 1<<logN, 8, 1, 32)
}

// Replaces returns the profile an imported sp would replace: the one
// with the same ID, which is the same profile exported earlier.
func (d *Data) Replaces(sp *Space) *Space { return d.FindSpace(sp.ID) }

// Import adds imported profiles to the vault, each replacing the
// profile with its ID if there is one, and shows the first. A vault
// holding only one empty profile, as on a Mac Coffer has just been set
// up on, is replaced outright.
func (d *Data) Import(spaces []*Space) {
	if len(d.Spaces) == 1 && d.Spaces[0].IsEmpty() && findSpace(spaces, d.Spaces[0].ID) == nil {
		d.Spaces = nil
	}

	for _, sp := range spaces {
		replaced := false

		for i, old := range d.Spaces {
			if old.ID == sp.ID {
				d.Spaces[i], replaced = sp, true
				break
			}
		}

		if !replaced {
			d.Spaces = append(d.Spaces, sp)
		}
	}

	if len(spaces) > 0 {
		d.Current = spaces[0].ID
	}

	d.Normalize()
}

func findSpace(spaces []*Space, id string) *Space {
	for _, sp := range spaces {
		if sp.ID == id {
			return sp
		}
	}

	return nil
}
