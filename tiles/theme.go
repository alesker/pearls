package tiles

import (
	"image"
	"image/color"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
)

// Theme holds the terminal's reported default colors. If either is missing,
// the border alone marks the selection on framed tiles.
type Theme struct {
	Background color.Color
	Foreground color.Color
	Profile    colorprofile.Profile
}

func (t Theme) tint() color.Color {
	switch t.Profile {
	case colorprofile.NoTTY, colorprofile.ASCII, colorprofile.ANSI:
		return nil
	}
	for _, c := range []color.Color{t.Background, t.Foreground} {
		switch c.(type) {
		case nil, lipgloss.NoColor, ansi.BasicColor, ansi.IndexedColor:
			return nil
		}
	}
	bg := color.RGBAModel.Convert(t.Background).(color.RGBA)
	fg := color.RGBAModel.Convert(t.Foreground).(color.RGBA)
	blend := func(b, f uint8) uint8 {
		// 90% background and 10% foreground, rounded to the nearest byte.
		return uint8((9*int(b) + int(f) + 5) / 10)
	}
	return color.RGBA{R: blend(bg.R, fg.R), G: blend(bg.G, fg.G), B: blend(bg.B, fg.B), A: 255}
}

func (t Theme) highlight(canvas *lipgloss.Canvas, bounds image.Rectangle) {
	tint := t.tint()
	if tint == nil {
		return
	}
	// Apply the fill after composition so ANSI resets inside nested content
	// cannot punch holes in it. A wide glyph owns its continuation cells.
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			cell := canvas.CellAt(x, y)
			if cell.Width > 0 {
				cell.Style.Bg = tint
			}
		}
	}
}
