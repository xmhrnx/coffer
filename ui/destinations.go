package ui

import (
	"coffer/internal/vault"

	"github.com/xmhrnx/giode/v2"
)

// destinations shows where the app's secrets go, with the push buttons.
func (s *secretsSection) destinations(a *vault.App) giode.Element {
	global := a.IsGlobals()
	blocked := !global && len(s.root.data.PendingProfileSecrets(a)) > 0
	if !global && !blocked {
		if a.GitHubRepo != "" {
			s.pushGitHub.Set(s.root.pushLabel(a, forgeGitHub), "cloud-upload")
			s.pushGitHub.SetDisabled(s.root.isPushing(a, forgeGitHub))
		}
		if a.GitLabProject != "" {
			s.pushGitLab.Set(s.root.pushLabel(a, forgeGitLab), "cloud-upload")
			s.pushGitLab.SetDisabled(s.root.isPushing(a, forgeGitLab))
		}
	}
	return s.targets(a, global, blocked)
}
