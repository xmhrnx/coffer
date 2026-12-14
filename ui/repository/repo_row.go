package repository

import (
	"strings"
	"time"

	"coffer/internal/forge"
	"coffer/internal/vault"
	"coffer/ui/format"

	"github.com/xmhrnx/giode/v2"
)

func RepoRow(repo forge.Repo, app *vault.App, on bool, s giode.PressState) giode.Element {
	bg := ""

	switch {
	case on:
		bg = "theme.selected"
	case s.Hovered && app == nil:
		bg = "theme.hover"
	}

	sub := []string{}
	if repo.Description != "" {
		sub = append(sub, repo.Description)
	}

	if !repo.Updated.IsZero() {
		sub = append(sub, "updated "+format.Ago(repo.Updated, time.Now()))
	}

	st := giode.Styles{
		Width: -1, Align: "center", Gap: 11, Wrap: "nowrap", Padding: giode.SymmetricInset(10, 8),
		BorderRadius: 7, Background: bg, Cursor: "pointer",
	}
	if app != nil {
		st.Cursor = giode.CursorDefault
		st.Opacity = 0.6
	}

	return entry(repo, app, on, strings.Join(sub, " · "), st)
}
