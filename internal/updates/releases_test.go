package updates

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestUpdateFor(t *testing.T) {
	for _, tc := range []struct {
		platform, name string
	}{
		{"dmg", "Coffer-1.10.0-universal.dmg"},
		{"setup", "Coffer-1.10.0-amd64-setup.exe"},
		{"deb", "coffer_1.10.0-3_amd64.deb"},
		{"rpm", "coffer-1.10.0-3.x86_64.rpm"},
	} {
		r := release{Tag: "v1.10.0", Assets: []asset{fixture(tc.name, "data")}}
		for _, installed := range []string{"1.9.0", "v1.10.0-rc.1"} {
			if tag, err := r.updateFor(installed, target{tc.platform, "amd64"}); err != nil || tag.Tag != r.Tag {
				t.Errorf("%s from %s got %q, %v", tc.name, installed, tag.Tag, err)
			}
		}
		r.Assets[0].State = "starter"
		if _, err := r.updateFor("1.9.0", target{tc.platform, "amd64"}); err != ErrPending {
			t.Errorf("incomplete %s got %v", tc.name, err)
		}
	}

	for _, tc := range []struct {
		r    release
		want error
	}{
		{release{Tag: "1.9.0"}, nil},
		{release{Tag: "v1.8.2"}, nil},
		{release{Tag: "v2.0.0", Draft: true}, ErrCheck},
		{release{Tag: "v2.0.0", Prerelease: true}, ErrCheck},
		{release{Tag: "v2.0.0-beta.2"}, ErrCheck},
		{release{Tag: "v2.0.0/other"}, ErrCheck},
		{release{Tag: "v2.0"}, ErrCheck},
		{release{Tag: "v2.0.0", Assets: []asset{fixture("Coffer-2.0.0-universal.dmg", "data"), fixture("coffer_1.9.0-2_amd64.deb", "data")}}, ErrPending},
	} {
		if tag, err := tc.r.updateFor("1.9.0", target{"deb", "amd64"}); tag.Tag != "" || err != tc.want {
			t.Errorf("%+v got %q, %v", tc.r, tag.Tag, err)
		}
	}
}

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestCheckPublicFeed(t *testing.T) {
	names := []string{"Coffer-2.0.0-universal.dmg", "Coffer-2.0.0-amd64-setup.exe", "coffer_2.0.0-1_amd64.deb", "coffer-2.0.0-1.x86_64.rpm", "coffer_2.0.0-1_arm64.deb", "coffer-2.0.0-1.aarch64.rpm", "Coffer-2.0.0-arm64-setup.exe"}
	r := release{Tag: "2.0.0"}
	for _, name := range names {
		r.Assets = append(r.Assets, fixture(name, "data"))
	}
	raw, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	response := string(raw)
	for _, tc := range []struct {
		code       int
		body, want string
		err        error
	}{
		{200, response, "2.0.0", nil},
		{302, response, "", ErrCheck},
		{403, response, "", ErrCheck},
		{200, "{", "", ErrCheck},
		{200, response + strings.Repeat(" ", maxResponse), "", ErrCheck},
	} {
		requests := 0
		tr := transportFunc(func(req *http.Request) (*http.Response, error) {
			requests++
			if req.Method != "GET" || req.URL.String() != latestURL || req.Header.Get("Authorization") != "" || req.Header.Get("Cookie") != "" || req.Body != nil {
				t.Error("unexpected request to release feed")
			}
			return &http.Response{StatusCode: tc.code, Header: http.Header{"Location": {"https://example.org"}}, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
		})
		tag, err := check(context.Background(), "1.0.0", tr)
		if requests != 1 || tag.Tag != tc.want || err != tc.err {
			t.Errorf("HTTP %d got %d requests, %q, %v", tc.code, requests, tag.Tag, err)
		}
	}
}
