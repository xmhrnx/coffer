package updates

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestUpdateFor(t *testing.T) {
	for _, tc := range []struct {
		platform, name string
	}{
		{"darwin", "Coffer-1.10.0-universal.dmg"},
		{"windows", "Coffer-1.10.0-amd64-setup.exe"},
		{"linux", "coffer_1.10.0-3_amd64.deb"},
		{"linux", "coffer-1.10.0-3.x86_64.rpm"},
	} {
		r := release{Tag: "v1.10.0", Assets: []asset{{tc.name, "uploaded"}}}
		for _, installed := range []string{"1.9.0", "v1.10.0-rc.1"} {
			if tag, err := r.updateFor(installed, tc.platform); err != nil || tag != r.Tag {
				t.Errorf("%s from %s got %q, %v", tc.name, installed, tag, err)
			}
		}
		r.Assets[0].State = "starter"
		if _, err := r.updateFor("1.9.0", tc.platform); err != ErrPending {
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
		{release{Tag: "v2.0.0", Assets: []asset{{"Coffer-2.0.0-universal.dmg", "uploaded"}, {"coffer_1.9.0-2_amd64.deb", "uploaded"}}}, ErrPending},
	} {
		if tag, err := tc.r.updateFor("1.9.0", "linux"); tag != "" || err != tc.want {
			t.Errorf("%+v got %q, %v", tc.r, tag, err)
		}
	}
}

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestCheckPublicFeed(t *testing.T) {
	const response = `{"tag_name":"2.0.0","html_url":"https://example.org","assets":[
		{"state":"uploaded","name":"coffer_2.0.0-1_amd64.deb"},
		{"state":"uploaded","name":"Coffer-2.0.0-universal.dmg"},
		{"state":"uploaded","name":"Coffer-2.0.0-amd64-setup.exe"}]}`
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
		if requests != 1 || tag != tc.want || err != tc.err {
			t.Errorf("HTTP %d got %d requests, %q, %v", tc.code, requests, tag, err)
		}
	}
	const base = "https://github.com/xmhrnx/coffer/releases"
	if Page("2.0.0") != base+"/tag/2.0.0" || Page("../other") != base {
		t.Error("release link must stay on the Coffer releases page")
	}
}
