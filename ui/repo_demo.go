//go:build demo

package ui

import (
	"coffer/internal/forge"
	"context"
	"time"
)

func init() {
	demoLister = func(forgeKind) forge.Lister { return sampleLister{} }
	demoPusher = samplePusher{}
}

// samplePusher pretends to write secrets.
type samplePusher struct{}

func (samplePusher) User(context.Context) (string, error) { return "demo", nil }

func (samplePusher) Push(ctx context.Context, _ string, secrets map[string]string, progress func(done, total int)) error {
	i := 0

	for range secrets {
		select {
		case <-time.After(250 * time.Millisecond):
		case <-ctx.Done():
			return ctx.Err()
		}

		i++
		if progress != nil {
			progress(i, len(secrets))
		}
	}

	return nil
}

// sampleLister serves made-up repositories so demo builds call no
// service.
type sampleLister struct{}

func (sampleLister) Repos(ctx context.Context) ([]forge.Repo, error) {
	select {
	case <-time.After(600 * time.Millisecond):
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	now := time.Now()

	return []forge.Repo{
		{Path: "driftwood-labs/driftwood-ios", Name: "driftwood-ios", Description: "The Driftwood iPhone app", Private: true, DefaultBranch: "main", Updated: now.Add(-3 * time.Hour)},
		{Path: "driftwood-labs/harbor", Name: "harbor", Description: "Tide tables for sailors", Private: true, DefaultBranch: "main", Updated: now.Add(-50 * time.Hour)},
		{Path: "driftwood-labs/lantern-mac", Name: "lantern-mac", Description: "Menu bar flashlight", DefaultBranch: "main", Updated: now.Add(-20 * 24 * time.Hour)},
		{Path: "driftwood-labs/website", Name: "website", Description: "driftwood.example", DefaultBranch: "main", Updated: now.Add(-90 * 24 * time.Hour)},
	}, nil
}

func (sampleLister) Detect(_ context.Context, r forge.Repo) (forge.Detected, error) {
	time.Sleep(400 * time.Millisecond)

	switch r.Name {
	case "harbor":
		return forge.Detected{Name: "Harbor", BundleID: "com.driftwood.harbor", TeamID: "7QX2K9LM4P"}, nil
	case "lantern-mac":
		return forge.Detected{Name: "Lantern", BundleID: "com.driftwood.lantern"}, nil
	}

	return forge.Detected{}, nil
}
