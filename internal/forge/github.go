package forge

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"golang.org/x/crypto/nacl/box"
)

// GitHub writes Actions secrets with a personal access token that may
// change the repository's secrets ("Secrets: read and write" on a
// fine-grained token, or the repo scope on a classic one).
type GitHub struct {
	Token   string
	BaseURL string // "" means https://api.github.com
}

func (g GitHub) url(path string) string {
	base := strings.TrimSuffix(g.BaseURL, "/")
	if base == "" {
		base = "https://api.github.com"
	}

	return base + path
}

func (g GitHub) header() http.Header {
	return http.Header{
		"Authorization":        {"Bearer " + g.Token},
		"Accept":               {"application/vnd.github+json"},
		"X-Github-Api-Version": {"2022-11-28"},
	}
}

// User returns the token's login.
func (g GitHub) User(ctx context.Context) (string, error) {
	var u struct {
		Login string `json:"login"`
	}
	if err := call(ctx, http.MethodGet, g.url("/user"), g.header(), nil, &u); err != nil {
		return "", err
	}

	if strings.TrimSpace(u.Login) == "" {
		return "", errors.New("GitHub did not return a username")
	}

	return u.Login, nil
}

// Push encrypts each secret with the repository's public key and
// writes it.
func (g GitHub) Push(ctx context.Context, repo string, secrets map[string]string, progress func(done, total int)) error {
	repo = strings.Trim(strings.TrimPrefix(strings.TrimSpace(repo), "https://github.com/"), "/")
	if strings.Count(repo, "/") != 1 {
		return errors.New(`the GitHub repository should look like "owner/name"`)
	}

	names, err := secretNames(secrets)
	if err != nil {
		return err
	}

	var key struct {
		KeyID string `json:"key_id"`
		Key   string `json:"key"`
	}
	if err := call(ctx, http.MethodGet, g.url("/repos/"+repo+"/actions/secrets/public-key"), g.header(), nil, &key); err != nil {
		return err
	}

	raw, err := base64.StdEncoding.DecodeString(key.Key)
	if err != nil || len(raw) != 32 || key.KeyID == "" {
		return errors.New("GitHub sent an unexpected public key")
	}

	var pub [32]byte
	copy(pub[:], raw)

	for i, name := range names {
		sealed, err := box.SealAnonymous(nil, []byte(secrets[name]), &pub, rand.Reader)
		if err != nil {
			return err
		}

		body := map[string]string{"encrypted_value": base64.StdEncoding.EncodeToString(sealed), "key_id": key.KeyID}

		if err := call(ctx, http.MethodPut, g.url("/repos/"+repo+"/actions/secrets/"+url.PathEscape(name)), g.header(), body, nil); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}

		if progress != nil {
			progress(i+1, len(names))
		}
	}

	return nil
}
