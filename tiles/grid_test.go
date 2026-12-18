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
				{ID: "parent", TopLeft: " Session ", Content: tiles.Stack(
					tiles.Text("Summary"),
					tiles.Tile{ID: "child", TopLeft: " Pane ", Content: tiles.ContentFunc(func(width int) string {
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

	Context("with corner labels", func() {
		DescribeTable("places labels against their own corners without taking body rows", func(tile tiles.Tile) {
			const width = 16
			tile.Content = tiles.Text("body")
			lines := strings.Split(ansi.Strip(tile.Render(width)), "\n")
			Expect(lines).To(HaveLen(3))
			Expect(lines[1]).To(ContainSubstring("body"))
			edge := func(left, right string) string {
				bar := "─"
				if lipgloss.Width(bar) > 1 {
					bar = "-"
				}
				return left + strings.Repeat(bar, width-2-len(left)-len(right)) + right
			}
			Expect(ansi.Cut(lines[0], 1, width-1)).To(Equal(edge(tile.TopLeft, tile.TopRight)))
			Expect(ansi.Cut(lines[2], 1, width-1)).To(Equal(edge(tile.BottomLeft, tile.BottomRight)))
		},
			Entry("top left", tiles.Tile{TopLeft: "TL"}),
			Entry("top right", tiles.Tile{TopRight: "TR"}),
			Entry("bottom left", tiles.Tile{BottomLeft: "BL"}),
			Entry("bottom right", tiles.Tile{BottomRight: "BR"}),
			Entry("all four", tiles.Tile{TopLeft: "TL", TopRight: "TR", BottomLeft: "BL", BottomRight: "BR"}),
			Entry("no labels", tiles.Tile{}),
		)

		It("keeps labels, frame colors, selection fill and hit targets independent", func() {
			grid := tiles.Grid{Theme: tiles.Theme{Background: dark, Foreground: light}}
			label := lipgloss.NewStyle().Foreground(lipgloss.Green).Render("OK")
			tile := tiles.Tile{
				ID: "job", BorderColor: lipgloss.Cyan, TopLeft: label, TopRight: label,
				BottomLeft: label, BottomRight: label,
			}
			layout := grid.Layout(12, []tiles.Tile{tile}, "job")
			canvas := lipgloss.NewCanvas(12, 3).Compose(lipgloss.NewLayer(layout.Render()))
			for _, y := range []int{0, 2} {
				for x := range 12 {
					fg := lipgloss.Cyan
					if x == 1 || x == 2 || x == 9 || x == 10 {
						fg = lipgloss.Green
					}
					style := canvas.CellAt(x, y).Style
					Expect(style.Fg).To(Equal(fg), "foreground at (%d,%d)", x, y)
					Expect(style.Bg).NotTo(BeNil(), "selection at (%d,%d)", x, y)
					id, hit := layout.Hit(x, y)
					Expect(hit).To(BeTrue())
					Expect(id).To(Equal("job"))
				}
			}

			By("keeping an open color sequence within its label on a neutral frame")
			tile = tiles.Tile{TopLeft: "\x1b[31mA", TopRight: "B", BottomRight: "\x1b[32mC"}
			canvas = lipgloss.NewCanvas(12, 3).Compose(lipgloss.NewLayer(tile.Render(12)))
			Expect(canvas.CellAt(1, 0).Style.Fg).To(Equal(lipgloss.Red))
			Expect(canvas.CellAt(2, 0).Style.Fg).To(BeNil())
			Expect(canvas.CellAt(10, 0).Style.Fg).To(BeNil())
			Expect(canvas.CellAt(10, 2).Style.Fg).To(Equal(lipgloss.Green))
			Expect(canvas.CellAt(11, 2).Style.Fg).To(BeNil())
		})

		It("fits opposing labels without splitting wide characters or crossing corners", func() {
			tile := tiles.Tile{
				TopLeft: "1️⃣2️⃣3️⃣4️⃣", TopRight: "一二三四",
				BottomLeft: "A", BottomRight: "one\nline",
			}
			width := 3 + 2*(4+lipgloss.Width("…"))
			lines := strings.Split(ansi.Strip(tile.Render(width)), "\n")
			Expect(lines).To(HaveLen(3))
			Expect(lines[0]).To(ContainSubstring("1️⃣2️⃣…"))
			Expect(lines[0]).To(ContainSubstring("一二…"))
			Expect(lines[2]).To(ContainSubstring("one line"))
			for _, line := range lines {
				Expect(lipgloss.Width(line)).To(Equal(width))
			}
		})

		It("keeps the body of borderless tiles unchanged", func() {
			tile := tiles.Tile{Borderless: true, Content: tiles.Text("body")}
			before := tile.Render(20)
			tile.TopLeft, tile.TopRight, tile.BottomLeft, tile.BottomRight = "TL", "TR", "BL", "BR"
			Expect(tile.Render(20)).To(Equal(before))
		})
	})

	Context("with limited space", func() {
		DescribeTable("keeps the short label and the body that fits within a five-line frame", func(content string, body [3]string) {
			const width = 16
			tile := tiles.Tile{TopLeft: "界面界面界面", TopRight: "#42", Height: 5, Content: tiles.Text(content)}
			lines := strings.Split(ansi.Strip(tile.Render(width)), "\n")
			Expect(lines).To(HaveLen(5))
			Expect(lines[0]).To(ContainSubstring("…"))
			Expect(lines[0]).To(ContainSubstring("#42"))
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

		DescribeTable("keeps keycaps intact when clipping a corner label", func(left, right, want string, widthWithoutEllipsis int) {
			width := widthWithoutEllipsis + lipgloss.Width("…")
			tile := tiles.Tile{TopLeft: left, TopRight: right}
			top, _, _ := strings.Cut(ansi.Strip(tile.Render(width)), "\n")
			Expect(lipgloss.Width(top)).To(Equal(width))
			Expect(top).To(ContainSubstring(want))
			Expect(top).To(Or(HaveSuffix("╮"), HaveSuffix("+")))
		},
			Entry("on the left", "1️⃣2️⃣abcd", "", "1️⃣2️⃣…", 7),
			Entry("opposite a short label", "1️⃣2️⃣abcd", "#1", "1️⃣…", 7),
			Entry("on the right", "OK", "1️⃣2️⃣abcd", "1️⃣…", 7),
		)
	})

	Context("with a preferred range of width-to-height ratios", func() {
		DescribeTable("accounts for gaps when choosing how many columns fit", func(width, columns, tileWidth int) {
			grid := tiles.Grid{ColumnGap: 2}
			grid.SetAspectRatio(5, 2.5, 3.5) // 13–17 whole cells per tile.
			Expect(grid.Measure(width)).To(Equal(tiles.Metrics{Columns: columns, TileWidth: tileWidth}))
		},
			Entry("before the grid has a size", 0, 1, 0),
			Entry("below the preferred minimum", 12, 1, 12),
			Entry("when a second column would be too narrow", 27, 1, 27),
			Entry("when two minimum widths fit exactly", 28, 2, 13),
			Entry("when four maximum widths fit even though five columns are possible", 74, 4, 17),
			Entry("when four columns would exceed the maximum", 75, 5, 13),
		)

		It("fits two 55-cell columns when the minimum is 25 × 2.2", func() {
			grid := tiles.Grid{ColumnGap: 2}
			grid.SetAspectRatio(25, 2.2, 3)
			Expect(grid.Measure(112)).To(Equal(tiles.Metrics{Columns: 2, TileWidth: 55}))
		})

		It("keeps one 123-cell column when the maximum is 15 × 8.2", func() {
			grid := tiles.Grid{ColumnGap: 2}
			grid.SetAspectRatio(15, 4, 8.2)
			Expect(grid.Measure(123)).To(Equal(tiles.Metrics{Columns: 1, TileWidth: 123}))
		})

		It("keeps the same column width across sparse and full groups", func() {
			m := tiles.New(tiles.WithAspectRatio(5, 2.5, 3.5), tiles.WithColumnGap(2))
			m.SetSize(49, 7)
			m.SetGroups([]tiles.Group{
				{ID: "one", Items: []tiles.Tile{{ID: "a"}}},
				{ID: "three", Items: []tiles.Tile{{ID: "b"}, {ID: "c"}, {ID: "d"}}},
			})
			Expect(m.Measure(49)).To(Equal(tiles.Metrics{Columns: 3, TileWidth: 15}))
			lines := strings.Split(ansi.Strip(m.View()), "\n")
			Expect(lipgloss.Width(strings.TrimRight(lines[0], " "))).To(Equal(15))
			Expect(lipgloss.Width(strings.TrimRight(lines[4], " "))).To(Equal(49))
		})

		It("lets nested content determine each tile's height", func() {
			grid := tiles.Grid{ColumnGap: 2}
			grid.SetAspectRatio(5, 2.5, 3.5)
			pane := tiles.Tile{Content: tiles.Text("job")}
			layout := grid.Layout(49, []tiles.Tile{
				{ID: "tall", Content: tiles.Stack(pane, pane, pane)},
				{ID: "short", Content: pane},
				{ID: "last", Content: tiles.Stack(pane, pane)},
			}, "tall")
			Expect(layout.SelectedBounds()).To(Equal(image.Rect(0, 0, 15, 11)))
			id, hit := layout.Hit(17, 4)
			Expect(hit).To(BeTrue())
			Expect(id).To(Equal("short"))
			_, hit = layout.Hit(17, 5)
			Expect(hit).To(BeFalse())
			id, hit = layout.Hit(34, 7)
			Expect(hit).To(BeTrue())
			Expect(id).To(Equal("last"))
		})
	})

	It("adds a column as soon as the tiles and gaps fit with minimum-width sizing", func() {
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
		items := []tiles.Tile{{ID: "a", TopLeft: " Frame "}}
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
