package tiles

import (
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/clipperhouse/displaywidth"
)

// Tile frames content with a titled border. Height includes the border;
// zero sizes the tile to its content. Only top-level grid tiles need an ID.
type Tile struct {
	ID          string
	Title       string
	TitleSuffix string // Reserved at the end of the title when space is tight.
	BorderColor color.Color
	Borderless  bool // Put the title on its own line and use the full width.
	Height      int
	Content     Content
}

// Render draws a standalone or nested tile. Selection belongs to the outer grid.
func (t Tile) Render(width int) string {
	return t.render(width, false)
}

func (t Tile) render(width int, selected bool) string {
	if width <= 0 {
		return ""
	}
	// A frame needs two borders, two padding cells and room for content.
	framed := !t.Borderless && width >= 5 && (t.Height == 0 || t.Height >= 3)
	inner, rows := width, t.Height
	if framed {
		inner -= 4
		if rows > 0 {
			rows -= 2
		}
	}
	var body string
	if t.Content != nil {
		body = t.Content.Render(inner)
	}
	if !framed && (t.Title != "" || t.TitleSuffix != "") {
		title := lipgloss.NewStyle().Bold(true).Render(t.title(width))
		body = title + "\n" + body
	}
	body = lipgloss.NewStyle().MaxWidth(inner).MaxHeight(rows).Render(body)
	frame := lipgloss.NewStyle().Width(width).Height(t.Height)
	if !framed {
		return frame.Render(body)
	}

	border := lipgloss.RoundedBorder()
	if selected {
		border = lipgloss.DoubleBorder()
	}
	// Use a single-cell frame when box-drawing characters are double-width.
	if lipgloss.Width(border.Top) > 1 {
		border = lipgloss.ASCIIBorder()
		if selected {
			border.Top, border.Bottom = "=", "="
			border.Left, border.Right = "!", "!"
		}
	}
	frame = frame.Border(border).Padding(0, 1)
	edge := lipgloss.NewStyle()
	if t.BorderColor != nil {
		frame = frame.BorderForeground(t.BorderColor)
		edge = edge.Foreground(t.BorderColor)
	}
	card := frame.Render(body)
	if (t.Title == "" && t.TitleSuffix == "") || width <= 5 {
		return card
	}
	// Keep at least one horizontal border cell after the title.
	title := t.title(width - 5)
	_, rest, _ := strings.Cut(card, "\n")
	return edge.Render(border.TopLeft+" ") + lipgloss.NewStyle().Bold(true).Render(title) +
		edge.Render(" "+strings.Repeat(border.Top, inner-lipgloss.Width(title))+border.TopRight) +
		"\n" + rest
}

func (t Tile) title(width int) string {
	inline := lipgloss.NewStyle().Inline(true)
	// Count whole graphemes, including keycaps that start with an ASCII digit.
	const ellipsis = "…"
	ellipsisWidth := lipgloss.Width(ellipsis)
	cells := displaywidth.Options{ControlSequences: true, EastAsianWidth: ellipsisWidth == 2}
	clip := func(text string, width int) string {
		tail := ellipsis
		if width < ellipsisWidth {
			tail = ""
		}
		return cells.TruncateString(inline.Render(text), width, tail)
	}
	suffix := clip(t.TitleSuffix, width)
	remaining := width - lipgloss.Width(suffix)
	if remaining <= 0 {
		return suffix
	}
	return clip(t.Title, remaining) + suffix
}
