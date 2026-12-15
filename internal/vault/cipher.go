package vault

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
)

func seal(key, plain []byte) ([]byte, error) {
	gcm, err := newGCM(key)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}

	out := append([]byte(magic), nonce...)

	return gcm.Seal(out, nonce, plain, []byte(magic)), nil
}

// openInPlace consumes the file buffer. Its caller clears the plaintext
// after decoding so large vaults need only one file-sized scratch buffer.
func openInPlace(key, sealed []byte) ([]byte, error) {
	gcm, err := newGCM(key)
	if err != nil {
		return nil, err
	}

	if len(sealed) < len(magic)+gcm.NonceSize() || string(sealed[:len(magic)]) != magic {
		return nil, errors.New("the vault file is damaged")
	}

	body := sealed[len(magic):]

	nonce, ciphertext := body[:gcm.NonceSize()], body[gcm.NonceSize():]
	plain, err := gcm.Open(ciphertext[:0], nonce, ciphertext, []byte(magic))
	if err != nil {
		return nil, errors.New("the vault can't be decrypted with the key in the Keychain")
	}

	return plain, nil
}

func newGCM(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	return cipher.NewGCM(block)
}
