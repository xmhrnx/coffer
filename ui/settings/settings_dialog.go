package settings

import (
	"github.com/xmhrnx/giode/v2"
)

type PageProps struct {
	Reason, GitHubState, GitLabState    string
	GitHubToken, CheckGitHub            giode.Element
	GitLabToken, GitLabURL, CheckGitLab giode.Element
	Orchard, Generator, Defaults        giode.Element
	Updates, Cancel, Save               giode.Element
}

func Page(d PageProps) giode.Element {
	sub := "GitHub and GitLab settings apply to this profile. Other settings apply to the whole vault."
	if d.Reason != "" {
		sub = d.Reason
	}
	return d.page(sub)
}
