package tiles_test

import (
	"image"
	"image/color"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/alesker/pearls/tiles"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestTiles(t *testing.T) {
	RegisterFailHandler(Fail)
	describeActivation(t)
	RunSpecs(t, "Tiles")
}

var _ = Describe("Tile layout", func() {
	dark := lipgloss.Color("#282828")
	light := lipgloss.Color("#ebdbb2")

	Context("with nested content", func() {
		It("shares the parent's width, selection fill and click target", func() {
			grid := tiles.Grid{
				MinWidth: 24, ColumnGap: 2, RowGap: 1,
				Theme: tiles.Theme{Background: dark, Foreground: light},
			}
			var nestedWidth int
			items := []tiles.Tile{
				{ID: "parent", Title: "Session", Content: tiles.Stack(
					tiles.Text("Summary"),
					tiles.Tile{ID: "child", Title: "Pane", Content: tiles.ContentFunc(func(width int) string {
						nestedWidth = width
						return lipgloss.NewStyle().Bold(true).Render("work") + " in progress"
					})},
				)},
				{ID: "short", Content: tiles.Text("Other")},
				{ID: "last", Content: tiles.Text("Last row")},
			}

			layout := grid.Layout(50, items, "parent")
			Expect(nestedWidth).To(Equal(16))
			Expect(layout.SelectedBounds()).To(Equal(image.Rect(0, 0, 24, 6)))
			view := layout.Render()
			plain := ansi.Strip(view)
			Expect(plain).To(ContainSubstring(" Session "))
			Expect(plain).To(ContainSubstring(" Pane "))
			Expect(plain).To(ContainSubstring("work in progress"))

			canvas := lipgloss.NewCanvas(50, 10).Compose(lipgloss.NewLayer(view))
			for y := range 10 {
				for x := range 50 {
					var want string
					switch {
					case x < 24 && y < 6:
						want = "parent"
					case x >= 26 && y < 3:
						want = "short"
					case x < 24 && y >= 7:
						want = "last"
					}
					id, hit := layout.Hit(x, y)
					Expect(id).To(Equal(want), "target at (%d,%d)", x, y)
					Expect(hit).To(Equal(want != ""), "hit at (%d,%d)", x, y)
					bg := canvas.CellAt(x, y).Style.Bg
					if want == "parent" {
						Expect(bg).NotTo(BeNil(), "missing fill at (%d,%d)", x, y)
						Expect(color.RGBAModel.Convert(bg)).To(Equal(lipgloss.Color("#3c3a36")), "fill at (%d,%d)", x, y)
					} else {
						Expect(bg).To(BeNil(), "fill leaked at (%d,%d)", x, y)
					}
				}
			}
		})
	})

	Context("with limited space", func() {
		DescribeTable("keeps the title suffix and the body that fits within a five-line frame", func(content string, body [3]string) {
			const width = 16
			tile := tiles.Tile{Title: "界面界面界面", TitleSuffix: "#42", Height: 5, Content: tiles.Text(content)}
			lines := strings.Split(ansi.Strip(tile.Render(width)), "\n")
			Expect(lines).To(HaveLen(5))
			Expect(lines[0]).To(ContainSubstring("…#42 "))
			Expect(lines[4]).To(Or(HaveSuffix("╯"), HaveSuffix("+")))
			for _, line := range lines {
				Expect(lipgloss.Width(line)).To(Equal(width), "line: %q", line)
			}
			for i, line := range lines[1:4] {
				Expect(strings.TrimSpace(ansi.Cut(line, 1, width-1))).To(Equal(body[i]), "body line %d", i+1)
			}
		},
			Entry("with an empty body", "", [3]string{}),
			Entry("with wide characters", "界面 👋🏾", [3]string{"界面 👋🏾"}),
			Entry("when the body needs clipping", "one\ntwo\nthree\nclipped", [3]string{"one", "two", "three"}),
		)

		It("wraps the word after a tab onto its own line", func() {
			tile := tiles.Tile{Content: tiles.Text("a\tb")}
			lines := strings.Split(ansi.Strip(tile.Render(7)), "\n")
			Expect(lines).To(HaveLen(4))
			Expect(lines[1]).To(ContainSubstring(" a   "))
			Expect(lines[2]).To(ContainSubstring(" b   "))
		})

		DescribeTable("keeps keycaps intact when clipping the title or suffix", func(title, suffix, want string, widthWithoutEllipsis int) {
			width := widthWithoutEllipsis + lipgloss.Width("…")
			tile := tiles.Tile{Title: title, TitleSuffix: suffix}
			top, _, _ := strings.Cut(ansi.Strip(tile.Render(width)), "\n")
			Expect(lipgloss.Width(top)).To(Equal(width))
			Expect(top).To(ContainSubstring(want + " "))
			Expect(top).To(Or(HaveSuffix("─╮"), HaveSuffix("-+")))
		},
			Entry("in the title", "1️⃣2️⃣abcd", "", "1️⃣2️⃣…", 9),
			Entry("before the reserved suffix", "1️⃣2️⃣abcd", "#1", "1️⃣…#1", 9),
			Entry("in a clipped suffix", "Task", "1️⃣2️⃣abcd", "1️⃣…", 8),
		)
	})

	It("adds a column only when the tiles and gaps fit", func() {
		grid := tiles.Grid{MinWidth: 34, ColumnGap: 2}
		Expect(grid.Measure(106)).To(Equal(tiles.Metrics{Columns: 3, TileWidth: 34}))
		Expect(grid.Measure(105).Columns).To(Equal(2))
	})

	It("treats negative row and column gaps as zero", func() {
		grid := tiles.Grid{MinWidth: 1, ColumnGap: -1, RowGap: -1}
		zeroGaps := tiles.Grid{MinWidth: 1}
		items := []tiles.Tile{
			{ID: "a", Content: tiles.Text("A")},
			{ID: "b", Content: tiles.Text("B")},
			{ID: "c", Content: tiles.Text("C")},
		}
		Expect(grid.Measure(2)).To(Equal(zeroGaps.Measure(2)))
		layout, want := grid.Layout(2, items, "c"), zeroGaps.Layout(2, items, "c")
		Expect(layout.Render()).To(Equal(want.Render()))
		Expect(layout.SelectedBounds()).To(Equal(want.SelectedBounds()))
	})

	DescribeTable("constrains movement at row boundaries", func(from, dx, dy, want int) {
		size := tiles.Metrics{Columns: 3}
		Expect(size.Move(from, 5, dx, dy)).To(Equal(want))
	},
		Entry("at the right edge", 2, 1, 0, 2),
		Entry("at the left edge", 3, -1, 0, 3),
		Entry("going down to a short row", 2, 0, 1, 4),
		Entry("going up from a short row", 4, 0, -1, 1),
		Entry("paging beyond the last row", 1, 0, 10, 4),
	)

	It("distinguishes a selected frame without color", func() {
		grid := tiles.Grid{}
		items := []tiles.Tile{{ID: "a", Title: "Frame"}}
		normal := strings.Split(ansi.Strip(grid.Layout(12, items, "").Render()), "\n")
		selected := strings.Split(ansi.Strip(grid.Layout(12, items, "a").Render()), "\n")
		for _, frame := range [][]string{normal, selected} {
			Expect(frame).To(HaveLen(3))
			for _, line := range frame {
				Expect(lipgloss.Width(line)).To(Equal(12))
			}
		}
		Expect(selected[1]).NotTo(Equal(normal[1]))
	})

	DescribeTable("tints selection only with usable terminal colors", func(theme tiles.Theme, wantBG string) {
		g := tiles.Grid{MinWidth: 20, Theme: theme}
		view := g.Layout(20, []tiles.Tile{{ID: "a"}}, "a").Render()
		if wantBG == "" {
			Expect(view).NotTo(ContainSubstring("48;"))
		} else {
			Expect(view).To(ContainSubstring(wantBG))
		}
	},
		Entry("light theme", tiles.Theme{Background: lipgloss.Color("#fbf1c7"), Foreground: lipgloss.Color("#3c3836")}, "48;2;232;223;185"),
		Entry("black background", tiles.Theme{Background: color.Black, Foreground: color.White}, "48;2;26;26;26"),
		Entry("white background", tiles.Theme{Background: color.White, Foreground: color.Black}, "48;2;230;230;230"),
		Entry("256 colors", tiles.Theme{Background: dark, Foreground: light, Profile: colorprofile.ANSI256}, "48;2;60;58;54"),
		Entry("missing foreground", tiles.Theme{Background: dark}, ""),
		Entry("missing background", tiles.Theme{Foreground: light}, ""),
		Entry("palette color", tiles.Theme{Background: dark, Foreground: lipgloss.ANSIColor(7)}, ""),
		Entry("16 colors", tiles.Theme{Background: dark, Foreground: light, Profile: colorprofile.ANSI}, ""),
	)
})
