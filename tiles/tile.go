package tiles

import (
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/clipperhouse/displaywidth"
)

// Tile frames content with optional corner labels. Height includes the border;
// zero sizes the tile to its content. Only top-level grid tiles need an ID.
type Tile struct {
	ID string

	// Labels are inline, ANSI-styled strings. Include any desired padding.
	// Opposing labels share the edge and clip at grapheme boundaries.
	TopLeft     string
	TopRight    string
	BottomLeft  string
	BottomRight string

	BorderColor color.Color
	Borderless  bool // Omit the frame and labels and use the full width for content.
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
	line := func(start, bar, end, left, right string) string {
		// Leave one border cell between labels. Split crowded edges evenly,
		// lending unused cells to the longer label.
		inline := lipgloss.NewStyle().Inline(true)
		left, right = inline.Render(left), inline.Render(right)
		room := width - 3
		left = clipLabel(left, max((room+1)/2, room-lipgloss.Width(right)))
		right = clipLabel(right, room-lipgloss.Width(left))
		gap := width - 2 - lipgloss.Width(left) - lipgloss.Width(right)
		return edge.Render(start) + left + edge.Render(strings.Repeat(bar, gap)) + right + edge.Render(end)
	}
	if t.TopLeft != "" || t.TopRight != "" {
		_, rest, _ := strings.Cut(card, "\n")
		card = line(border.TopLeft, border.Top, border.TopRight, t.TopLeft, t.TopRight) + "\n" + rest
	}
	if t.BottomLeft != "" || t.BottomRight != "" {
		last := strings.LastIndexByte(card, '\n') + 1
		card = card[:last] + line(border.BottomLeft, border.Bottom, border.BottomRight, t.BottomLeft, t.BottomRight)
	}
	return card
}

func clipLabel(text string, width int) string {
	// Count whole graphemes, including keycaps that start with an ASCII digit.
	const ellipsis = "…"
	ellipsisWidth := lipgloss.Width(ellipsis)
	cells := displaywidth.Options{ControlSequences: true, EastAsianWidth: ellipsisWidth == 2}
	tail := ellipsis
	if width < ellipsisWidth {
		tail = ""
	}
	// A zero wrap width closes open ANSI styles and links without adding lines.
	return lipgloss.Wrap(cells.TruncateString(text, width, tail), 0, "")
}
