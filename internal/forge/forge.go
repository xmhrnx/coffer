// Package forge writes CI secrets to GitHub repositories and GitLab
// projects.
package forge

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Pusher writes secrets to one repository.
type Pusher interface {
	// User returns the account the token belongs to.
	User(ctx context.Context) (string, error)
	// Push writes each secret, replacing any of the same name, and
	// calls progress after each.
	Push(ctx context.Context, repo string, secrets map[string]string, progress func(done, total int)) error
}

var httpClient = &http.Client{Timeout: 30 * time.Second, CheckRedirect: sameOrigin}

// sameOrigin keeps tokens on the original server. Go can also rewrite a
// redirected PUT or POST into a GET. A successful GET does not confirm a write.
func sameOrigin(req *http.Request, via []*http.Request) error {
	if len(via) >= 10 {
		return errors.New("stopped after 10 redirects")
	}

	if req.Method != via[0].Method {
		return errors.New("refused a redirect that changed the request method")
	}

	return checkOrigin(via[0].URL, req.URL)
}

// checkOrigin applies the same rules to redirects and pagination links.
func checkOrigin(from, to *url.URL) error {
	if to.Scheme != from.Scheme || to.Host != from.Host || to.User != nil {
		return errors.New("refused a link outside the configured API origin")
	}

	return nil
}

// CheckURL returns an error unless raw is an https address; plain http
// is allowed only to this Mac, where a token can't be overheard.
func CheckURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil {
		return errors.New("enter a server address without embedded credentials")
	}

	if u.Scheme == "https" {
		return nil
	}

	if ip := net.ParseIP(u.Hostname()); u.Scheme == "http" && (u.Hostname() == "localhost" || ip != nil && ip.IsLoopback()) {
		return nil
	}

	return errors.New("use an https:// address, so the token isn't sent in the clear")
}

// ErrTooLarge is a reply larger than a request allows.
var ErrTooLarge = errors.New("the reply is too large")

// validName matches names that are safe in an API path; GitHub and
// GitLab both allow only these.
var validName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// secretNames validates the entire batch before the first write.
func secretNames(secrets map[string]string) ([]string, error) {
	names := sortedNames(secrets)
	for _, name := range names {
		if !validName.MatchString(name) {
			return nil, fmt.Errorf("%q isn't a valid secret name", name)
		}
	}

	return names, nil
}

// apiError is a failed API call, with the service's own message.
type apiError struct {
	Status  int
	Message string
}

func (e *apiError) Error() string {
	switch e.Status {
	case http.StatusUnauthorized:
		return "the token was refused — check it in Settings"
	case http.StatusForbidden:
		return "the token can't change this repository's secrets: " + e.Message
	case http.StatusNotFound:
		return "repository not found, or the token can't see it"
	}

	return fmt.Sprintf("%d %s", e.Status, e.Message)
}

// call sends a JSON request and decodes a JSON reply into out (if
// non-nil).
func call(ctx context.Context, method, url string, header http.Header, body, out any) error {
	data, _, err := send(ctx, method, url, header, body, 1<<20)
	if err != nil {
		return err
	}

	if out != nil {
		return json.Unmarshal(data, out)
	}

	return nil
}

// send makes a request and returns the reply's body and headers; a
// failed status is an *apiError, and a body over limit bytes is
// ErrTooLarge.
func send(ctx context.Context, method, url string, header http.Header, body any, limit int64) ([]byte, http.Header, error) {
	var rd io.Reader

	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, nil, err
		}

		rd = bytes.NewReader(b)
	}

	if err := CheckURL(url); err != nil {
		return nil, nil, err
	}

	req, err := http.NewRequestWithContext(ctx, method, url, rd)
	if err != nil {
		return nil, nil, err
	}

	req.Header = header.Clone()
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	res, err := httpClient.Do(req)
	if err != nil {
		return nil, nil, err
	}

	defer func() { _ = res.Body.Close() }()

	data, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil {
		return nil, nil, err
	}

	if int64(len(data)) > limit {
		return nil, nil, ErrTooLarge
	}

	if res.StatusCode >= 300 {
		var msg struct {
			Message any `json:"message"`
			Error   any `json:"error"`
		}

		_ = json.Unmarshal(data, &msg) // a body that isn't JSON falls back to the status
		text := flatten(firstSet(msg.Message, msg.Error, res.Status))

		return nil, nil, &apiError{Status: res.StatusCode, Message: text}
	}

	return data, res.Header, nil
}

func firstSet(vals ...any) any {
	for _, v := range vals {
		if v != nil && v != "" {
			return v
		}
	}

	return ""
}

func sortedNames[V any](m map[string]V) []string {
	return slices.Sorted(maps.Keys(m))
}

// flatten turns an API's message into a sentence: GitLab answers some
// requests with {"key": ["has already been taken"]}.
func flatten(v any) string {
	switch m := v.(type) {
	case map[string]any:
		parts := make([]string, 0, len(m))
		for _, k := range sortedNames(m) {
			parts = append(parts, strings.TrimSpace(k+" "+flatten(m[k])))
		}

		return strings.Join(parts, "; ")
	case []any:
		parts := make([]string, 0, len(m))
		for _, e := range m {
			parts = append(parts, flatten(e))
		}

		return strings.Join(parts, ", ")
	}

	return fmt.Sprint(v)
}
