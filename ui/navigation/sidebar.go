package navigation

import (
	"github.com/xmhrnx/giode/v2"
)

type SidebarProps struct {
	Count                              int
	Spaces, Search, Globals, FromRepos giode.Element
	Available                          bool
	Add, List, Settings, Lock, Update  giode.Element
}
