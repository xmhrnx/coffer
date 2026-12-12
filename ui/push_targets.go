package ui

import (
	"errors"
	"strings"

	"coffer/internal/forge"
	"coffer/internal/vault"
)

// secretTarget is one repository a single secret goes to.
type secretTarget struct {
	app   *vault.App
	kind  forgeKind
	p     forge.Pusher
	repo  string
	value string
}

// errNoToken is returned when an app is linked to a service with no
// token in Settings.
var errNoToken = errors.New("no token")

// pusherFor returns the pusher and repository for a's link to k, nil
// when a isn't linked to k, or errNoToken.
func (r *Root) pusherFor(a *vault.App, k forgeKind) (forge.Pusher, string, error) {
	p, repo, err := r.realPusherFor(a, k)
	if p != nil && demoPusher != nil {
		p = demoPusher
	}

	return p, repo, err
}

// demoPusher stands in for GitHub and GitLab in demo builds.
var demoPusher forge.Pusher

func (r *Root) realPusherFor(a *vault.App, k forgeKind) (forge.Pusher, string, error) {
	acc := r.data.Accounts

	switch k {
	case forgeGitHub:
		if a.GitHubRepo == "" {
			return nil, "", nil
		}

		if acc.GitHubToken == "" {
			return nil, "", errNoToken
		}

		return forge.GitHub{Token: acc.GitHubToken}, a.GitHubRepo, nil
	case forgeGitLab:
		if a.GitLabProject == "" {
			return nil, "", nil
		}

		if acc.GitLabToken == "" {
			return nil, "", errNoToken
		}

		return forge.GitLab{Token: acc.GitLabToken, BaseURL: acc.GitLabURL}, a.GitLabProject, nil
	}

	return nil, "", nil
}

// secretTargets lists where pushing s from owner sends it: owner's
// repositories, or for a global every linked app that gets it, with the
// value each one gets. missing lists the services that need a token.
// If any linked target has unconfirmed profiles, no targets may be pushed.
func (r *Root) secretTargets(owner *vault.App, s *vault.CISecret) (targets []secretTarget, missing []forgeKind, blocked []string) {
	apps := []*vault.App{owner}
	if owner.IsGlobals() {
		apps = nil

		for _, a := range r.data.Apps {
			for _, e := range r.data.EffectiveSecrets(a) {
				if e.CISecret == s && e.Applies() {
					apps = append(apps, a)
					break
				}
			}
		}
	}

	need := map[forgeKind]bool{}

	for _, a := range apps {
		if a.GitHubRepo != "" || a.GitLabProject != "" {
			if names := pendingProfileNames(r.data, a); len(names) > 0 {
				blocked = append(blocked, a.Name+": "+strings.Join(names, ", "))
				continue
			}
		}
		v, err := r.data.Resolve(a, s)
		for _, k := range []forgeKind{forgeGitHub, forgeGitLab} {
			p, repo, perr := r.pusherFor(a, k)
			switch {
			case errors.Is(perr, errNoToken):
				need[k] = true
			case p != nil && err == nil:
				targets = append(targets, secretTarget{a, k, p, repo, v})
			}
		}
	}

	for _, k := range []forgeKind{forgeGitHub, forgeGitLab} {
		if need[k] {
			missing = append(missing, k)
		}
	}

	if len(blocked) > 0 {
		return nil, missing, blocked
	}
	return targets, missing, nil
}
