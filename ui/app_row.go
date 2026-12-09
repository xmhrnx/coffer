package ui

import (
	"coffer/internal/vault"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/xmhrnx/giode/v2"
)

// appRow is one app in the sidebar.
type appRow struct {
	*giode.PressableElement
	root     *Root
	app      *vault.App
	selected bool
	issues   *giode.TooltipElement
}

func newAppRow(r *Root) *appRow {
	row := &appRow{root: r}
	row.issues = giode.Tooltip(issueDot(), "", giode.Styles{FontSize: 12})
	row.PressableElement = giode.Pressable(row.content).OnPrimaryClick(func(giode.ClickEvent) {
		if row.app != nil {
			r.selectApp(row.app.ID)
		}
	})

	return row
}

// with points the row at a, for this frame.
func (row *appRow) with(a *vault.App, selected bool) *appRow {
	row.app, row.selected = a, selected
	row.Label(a.Name)

	return row
}

func (row *appRow) content(s giode.PressState) giode.Element {
	a := row.app
	bg := ""

	switch {
	case row.selected:
		bg = "theme.selected"
	case s.Hovered:
		bg = "theme.hover"
	}

	sub := a.BundleID
	if sub == "" {
		sub = fmt.Sprintf("%d items", len(a.Items))
	}

	trail := []giode.Element{giode.Text(strconv.Itoa(len(a.Items)), giode.Styles{Color: "theme.faint", FontSize: 11.5})}
	if issues := row.root.data.Issues(a, time.Now()); len(issues) > 0 {
		row.issues.SetContent(strings.Join(issues, "\n"))
		trail = append([]giode.Element{row.issues}, trail...)
	}

	return giode.Row(giode.Styles{
		Width: -1, Align: giode.AlignCenter, Gap: 11, Padding: giode.SymmetricInset(10, 8),
		BorderRadius: 9, Background: bg, Cursor: giode.CursorPointer, Wrap: giode.WrapNoWrap,
	},
		avatar(a.Name, a.Color, 32),
		giode.Stack(giode.Styles{FlexGrow: 1, Gap: 2},
			giode.Text(a.Name, giode.Styles{
				Color: "theme.text", FontSize: 13.5, FontWeight: giode.FontWeightSemiBold,
				TextOverflow: giode.TextOverflowEllipsis,
			}),
			giode.Text(sub, giode.Styles{Color: "theme.muted", FontSize: 11.5, TextOverflow: giode.TextOverflowEllipsis}),
		),
		giode.Row(giode.Styles{Gap: 8, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap}, trail...),
	)
}

// issueDot marks a row whose app has something wrong.
func issueDot() giode.Element {
	return giode.Box(giode.Styles{Padding: giode.UniformInset(3)},
		giode.Box(giode.Styles{Width: 8, Height: 8, BorderRadius: 4, Background: "theme.danger"}))
}
