// Package tiles provides an interactive tile grid for Bubble Tea. Use Model
// for input and scrolling, or Grid for standalone layout and hit testing.
//
//	grid := tiles.Grid{MinWidth: 34, ColumnGap: 2, RowGap: 1}
//	items := []tiles.Tile{
//		{ID: "one", TopLeft: " Build ", TopRight: "2 jobs", Content: tiles.Stack(
//			tiles.Tile{TopLeft: " Compile ", Content: tiles.Text("Done")},
//			tiles.Tile{TopLeft: " Test ", Content: tiles.Text("Running")},
//		)},
//		{ID: "two", TopLeft: " Deploy ", BottomLeft: "staging", BottomRight: "Waiting", Height: 5},
//	}
//	layout := grid.Layout(80, items, "one")
//	frame := layout.Render()
//	id, hit := layout.Hit(3, 3) // "one", true, even inside Compile.
package tiles

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// Content renders plain or ANSI-styled lines at the available cell width.
// A Tile is itself Content.
type Content interface {
	Render(width int) string
}

// Text wraps text at word boundaries, preserving styles and explicit newlines.
type Text string

func (t Text) Render(width int) string {
	// Match Lip Gloss's four-space tabs before computing line breaks.
	return lipgloss.Wrap(strings.ReplaceAll(string(t), "\t", "    "), width, "")
}

// ContentFunc adapts a width-aware renderer to Content.
type ContentFunc func(width int) string

func (f ContentFunc) Render(width int) string { return f(width) }

// Stack arranges content vertically, giving each child the full available width.
func Stack(children ...Content) Content {
	return ContentFunc(func(width int) string {
		lines := make([]string, len(children))
		for i, child := range children {
			lines[i] = child.Render(width)
		}
		return strings.Join(lines, "\n")
	})
}
