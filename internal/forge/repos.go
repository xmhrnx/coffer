package forge

import (
	"context"
	"time"
)

// Repo is a repository or project the token can see.
type Repo struct {
	Path          string // "owner/name", or GitLab's "group/sub/project"
	Name          string
	Description   string
	Private       bool
	DefaultBranch string
	Updated       time.Time
}

// Detected is what a repository's own files say about the app in it.
type Detected struct {
	Name     string // the product name, if a project file has one
	BundleID string
	TeamID   string
}

// Lister lists the repositories a token can see and reads an app's IDs
// from one.
type Lister interface {
	Repos(ctx context.Context) ([]Repo, error)
	Detect(ctx context.Context, r Repo) (Detected, error)
}

// maxRepos caps a listing; tokens for large organizations see thousands.
const maxRepos = 1000
