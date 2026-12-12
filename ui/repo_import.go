package ui

import (
	"fmt"
	"sync"
	"time"

	"coffer/internal/forge"
	"coffer/internal/vault"
	"coffer/ui/format"
	"coffer/ui/theme"

	"github.com/xmhrnx/giode/v2"
)

// commit adds an app for each picked repository and reads their IDs in
// the background.
func (d *repoDialog) commit() {
	r := d.root
	team := r.data.UsualTeamID()

	news := d.newApps(team)
	if len(news) == 0 {
		return
	}

	before := len(r.data.Apps)
	for _, n := range news {
		r.data.Apps = append(r.data.Apps, n.app)
	}

	if !r.save() {
		clear(r.data.Apps[before:])
		r.data.Apps = r.data.Apps[:before]
		return
	}

	d.close()
	r.selectApp(news[0].app.ID)
	r.toasts.Show(giode.ToastSuccess, "Added "+format.Count(len(news), "app")+" — reading their bundle IDs…")
	r.detectApps(d.lister(d.kind), team, news)
}

// repoApp is an app added for a repository.
type repoApp struct {
	app  *vault.App
	repo forge.Repo
}

// newApps makes an app for each picked repository not linked yet.
func (d *repoDialog) newApps(team string) []repoApp {
	r := d.root

	var news []repoApp

	for _, repo := range d.repos[d.kind] {
		if !d.picked[repo.Path] || d.linked(repo.Path) != nil {
			continue
		}

		a := &vault.App{
			ID: vault.NewID(), Name: repo.Name, TeamID: team, Created: time.Now(),
			Color: (len(r.data.Apps) + len(news)) % len(theme.Accents),
		}
		if d.kind == forgeGitHub {
			a.GitHubRepo = repo.Path
		} else {
			a.GitLabProject = repo.Path
		}

		news = append(news, repoApp{a, repo})
	}

	return news
}

// detectApps reads each new app's IDs from its repository, four at a
// time, and fills in what the app still lacks.
func (r *Root) detectApps(l forge.Lister, team string, news []repoApp) {
	space := r.data

	ctx, cancel := r.background(2 * time.Minute)
	go func() {
		defer cancel()

		found := make([]forge.Detected, len(news))

		var wg sync.WaitGroup

		sem := make(chan struct{}, 4)

		for i, n := range news {
			if ctx.Err() != nil {
				break
			}
			sem <- struct{}{}
			wg.Go(func() {
				defer func() { <-sem }()

				found[i], _ = l.Detect(ctx, n.repo) // a repository the token can't read is left as it is
			})
		}

		wg.Wait()
		r.app.Post(func() {
			if r.data != space {
				return // locked, or another profile
			}

			original := make([]vault.App, len(news))
			for i, n := range news {
				original[i] = *n.app
			}
			ids := applyDetected(space, team, news, found)
			if !r.save() {
				for i, n := range news {
					*n.app = original[i]
				}
				return
			}
			if ids == 0 {
				r.toasts.Show(giode.ToastInfo, "No bundle IDs found in those repositories; add them in each app's settings")
				return
			}

			r.toasts.Show(giode.ToastSuccess, fmt.Sprintf("Found bundle IDs for %d of %s", ids, format.Count(len(news), "app")))
		})
	}()
}

// applyDetected fills in the IDs found for news, keeping what the user
// set meanwhile, and returns how many bundle IDs it filled in.
func applyDetected(space *vault.Space, team string, news []repoApp, found []forge.Detected) int {
	ids := 0

	for i, n := range news {
		a, det := n.app, found[i]
		if space.FindApp(a.ID) != a {
			continue
		}

		if det.BundleID != "" && a.BundleID == "" {
			a.BundleID = det.BundleID
			ids++
		}

		if det.TeamID != "" && (a.TeamID == "" || a.TeamID == team) {
			a.TeamID = det.TeamID
		}

		if det.Name != "" && a.Name == n.repo.Name {
			a.Name = det.Name
		}
	}

	return ids
}
