package navigation

import (
	"github.com/xmhrnx/giode/v2"
)

type SidebarProps struct {
	Count                              int
	Spaces, Search, Globals, FromRepos giode.Element
	Add, List, Settings, Lock          giode.Element
}
