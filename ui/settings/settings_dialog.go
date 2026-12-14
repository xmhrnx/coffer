package settings

import (
	"github.com/xmhrnx/giode/v2"
)

type PageProps struct {
	Reason, GitHubState, GitLabState    string
	GitHubToken, CheckGitHub            giode.Element
	GitLabToken, GitLabURL, CheckGitLab giode.Element
	Orchard, Generator, Defaults        giode.Element
	Cancel, Save                        giode.Element
}

func Page(d PageProps) giode.Element {
	sub := "GitHub and GitLab tokens apply to this profile. Orchard and password defaults apply to the whole vault."
	if d.Reason != "" {
		sub = d.Reason
	}
	return d.page(sub)
}
