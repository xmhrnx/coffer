// Package forge writes CI secrets to GitHub repositories and GitLab
// projects.
package forge

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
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

var httpClient = &http.Client{Timeout: 30 * time.Second}

// apiError is a failed API call, with the service's own message.
type apiError struct {
	Status  int
	Message string
}

func (e *apiError) Error() string {
	switch e.Status {
	case http.StatusUnauthorized:
		return "the token was refused — check it in Connections"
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
	if out != nil && len(data) > 0 {
		return json.Unmarshal(data, out)
	}
	return nil
}

// send makes a request and returns the reply's body, up to limit
// bytes, and headers; a failed status is an *apiError.
func send(ctx context.Context, method, url string, header http.Header, body any, limit int64) ([]byte, http.Header, error) {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, nil, err
		}
		rd = strings.NewReader(string(b))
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
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, limit))
	if err != nil {
		return nil, nil, err
	}
	if res.StatusCode >= 300 {
		var msg struct {
			Message any `json:"message"`
			Error   any `json:"error"`
		}
		json.Unmarshal(data, &msg)
		text := fmt.Sprint(firstSet(msg.Message, msg.Error, res.Status))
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

func sortedNames(m map[string]string) []string {
	names := make([]string, 0, len(m))
	for n := range m {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}
