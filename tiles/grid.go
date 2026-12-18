package tiles

import (
	"image"
	"math"

	"charm.land/lipgloss/v2"
)

// Grid lays out equal-width tiles in rows as tall as their tallest tile.
// Widths and gaps are measured in terminal cells. Negative gaps count as zero.
// The zero value uses one full-width column. MinWidth alone packs as many
// columns as fit. MaxWidth prefers the fewest columns that keep tiles within
// that width, giving MinWidth priority when both limits cannot be met.
type Grid struct {
	MinWidth  int
	MaxWidth  int
	ColumnGap int
	RowGap    int
	Theme     Theme
}

// SetAspectRatio sets MinWidth and MaxWidth from a preferred range of terminal
// columns per row. The reference height is shared across the grid and does
// not constrain the rendered height of any tile.
func (g *Grid) SetAspectRatio(referenceHeight int, minRatio, maxRatio float64) {
	// Allow one floating-point step of rounding error at either boundary.
	// For example, 15 rows at 8.2 cells per row can multiply to just under 123.
	height := float64(referenceHeight)
	g.MinWidth = int(math.Ceil(math.Nextafter(height*minRatio, math.Inf(-1))))
	g.MaxWidth = int(math.Floor(math.Nextafter(height*maxRatio, math.Inf(1))))
}

func (g Grid) columnGap() int { return max(0, g.ColumnGap) }
func (g Grid) rowGap() int    { return max(0, g.RowGap) }

// Metrics describes a grid at a particular width, independent of its contents.
type Metrics struct {
	Columns   int
	TileWidth int
}

// Measure returns the same column geometry used by Layout at this width.
func (g Grid) Measure(width int) Metrics {
	gap := g.columnGap()
	columns := 1
	if g.MinWidth > 0 || g.MaxWidth > 0 {
		// Count a trailing gap so every column uses the same amount of space.
		available := width + gap
		columns = available / (max(1, g.MinWidth) + gap)
		if g.MaxWidth > 0 {
			// Round up to add a column only when the current ones are too wide.
			preferred := 1 + (available-1)/(g.MaxWidth+gap)
			columns = min(columns, preferred)
		}
		columns = max(1, columns)
	}
	return Metrics{Columns: columns, TileWidth: (width - (columns-1)*gap) / columns}
}

// Move moves an index by columns and rows without wrapping horizontally.
// Vertical moves into a short last row land on its nearest tile.
func (m Metrics) Move(index, count, dx, dy int) int {
	if count == 0 {
		return 0
	}
	row := min(max(0, index/m.Columns+dy), (count-1)/m.Columns)
	col := min(max(0, index%m.Columns+dx), m.Columns-1)
	return min(row*m.Columns+col, count-1)
}

// Layout is a snapshot for both drawing and hit testing, relative to the grid origin.
type Layout struct {
	compositor *lipgloss.Compositor
	theme      Theme
	selection  image.Rectangle
}

// Layout arranges items in row order. Use unique, nonempty IDs for clickable
// tiles. Nested content is part of the outer tile's click target.
func (g Grid) Layout(width int, items []Tile, selectedID string) Layout {
	if width <= 0 || len(items) == 0 {
		return Layout{}
	}
	size := g.Measure(width)
	columnStep, rowGap := size.TileWidth+g.columnGap(), g.rowGap()
	layers := make([]*lipgloss.Layer, 0, len(items))
	layout := Layout{theme: g.Theme}
	var y, height int
	for i, tile := range items {
		col := i % size.Columns
		if i > 0 && col == 0 {
			y += height + rowGap
			height = 0
		}
		x := col * columnStep
		selected := selectedID != "" && tile.ID == selectedID
		layer := lipgloss.NewLayer(tile.render(size.TileWidth, selected)).ID(tile.ID).X(x).Y(y)
		layers = append(layers, layer)
		height = max(height, layer.Height())
		if selected {
			layout.selection = image.Rect(x, y, x+layer.Width(), y+layer.Height())
		}
	}
	layout.compositor = lipgloss.NewCompositor(layers...)
	return layout
}

// SelectedBounds returns the selected tile's rectangle, or an empty rectangle.
func (l Layout) SelectedBounds() image.Rectangle { return l.selection }

// Hit ignores gaps, empty slots, and space below shorter tiles in a row.
func (l Layout) Hit(x, y int) (string, bool) {
	if l.compositor == nil {
		return "", false
	}
	hit := l.compositor.Hit(x, y)
	return hit.ID(), !hit.Empty()
}

// Render draws the grid as ANSI-styled lines without a trailing newline.
func (l Layout) Render() string {
	if l.compositor == nil {
		return ""
	}
	bounds := l.compositor.Bounds()
	canvas := lipgloss.NewCanvas(bounds.Dx(), bounds.Dy()).Compose(l.compositor)
	l.theme.highlight(canvas, l.selection)
	return canvas.Render()
}
