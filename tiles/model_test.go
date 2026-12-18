package tiles_test

import (
	"image"
	"image/color"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/alesker/pearls/tiles"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func send(m *tiles.Model, msg tea.Msg) tea.Cmd {
	next, cmd := m.Update(msg)
	*m = next
	return cmd
}

var _ = Describe("The interactive tile grid", func() {
	It("honors focus and custom bindings", func() {
		m := tiles.New(tiles.WithMinWidth(12))
		m.SetItems([]tiles.Tile{{ID: "one"}, {ID: "two"}})
		m.KeyMap.Right.SetKeys("n")
		next := tea.KeyPressMsg{Code: 'n', Text: "n"}
		send(&m, tea.WindowSizeMsg{Width: 24, Height: 6})
		send(&m, next)
		Expect(m.SelectedID()).To(Equal("one"))
		Expect(lipgloss.Width(m.View())).To(Equal(24))

		m.Focus()
		send(&m, tea.KeyPressMsg{Code: tea.KeyRight})
		Expect(m.SelectedID()).To(Equal("one"))
		send(&m, next)
		Expect(m.SelectedID()).To(Equal("two"))
		m.Blur()
		send(&m, tea.MouseClickMsg{X: 1, Y: 1, Button: tea.MouseLeft})
		Expect(send(&m, tea.KeyPressMsg{Code: tea.KeyEnter})).To(BeNil())
		Expect(m.SelectedID()).To(Equal("two"))
	})

	It("updates the selection tint when the terminal color profile changes", func() {
		m := tiles.New()
		m.SetSize(12, 3)
		m.SetItems([]tiles.Tile{{ID: "a"}})
		send(&m, tea.ColorProfileMsg{Profile: colorprofile.ANSI})
		send(&m, tea.ForegroundColorMsg{Color: color.White})
		send(&m, tea.BackgroundColorMsg{Color: color.Black})
		Expect(m.View()).NotTo(ContainSubstring("48;"))

		send(&m, tea.ColorProfileMsg{Profile: colorprofile.TrueColor})
		Expect(m.View()).To(ContainSubstring("48;2;"))
	})

	It("pages fixed-height tiles in whole rows", func() {
		m := tiles.New(tiles.WithMinWidth(10), tiles.WithColumnGap(2), tiles.WithRowGap(1))
		m.Focus()
		m.SetSize(22, 8)
		var rendered []string
		var items []tiles.Tile
		for _, id := range strings.Fields("A B C D E F G H I") {
			items = append(items, tiles.Tile{ID: id, Height: 3, Content: tiles.ContentFunc(func(int) string {
				rendered = append(rendered, id)
				return id
			})})
		}
		m.SetItems(items)
		Expect(rendered).To(HaveExactElements("A", "B", "C", "D"))
		send(&m, tea.MouseWheelMsg{Button: tea.MouseWheelDown})
		Expect(m.SelectedID()).To(Equal("C"))
		Expect(m.YOffset()).To(Equal(4))
		send(&m, tea.KeyPressMsg{Code: tea.KeyPgDown})
		Expect(m.SelectedID()).To(Equal("G"))
		Expect(ansi.Strip(m.View())).To(ContainSubstring(" G "))
		Expect(m.YOffset()).To(Equal(8))
		send(&m, tea.KeyPressMsg{Code: tea.KeyPgUp})
		Expect(m.SelectedID()).To(Equal("C"))
		Expect(m.YOffset()).To(Equal(4))
	})

	When("resized or refreshed", func() {
		It("keeps selection and click targets aligned through resize, reorder and empty refresh", func() {
			m := tiles.New(tiles.WithMinWidth(12))
			m.Focus()
			m.SetSize(24, 3)
			items := []tiles.Tile{{ID: "A", Height: 3}, {ID: "B", Height: 3}, {ID: "C", Height: 3}}
			m.SetItems(items)
			m.Select("B")
			m.SetSize(12, 3)
			Expect(m.SelectedID()).To(Equal("B"))
			Expect(m.YOffset()).To(Equal(3))
			send(&m, tea.MouseClickMsg{X: 1, Y: 1, Button: tea.MouseLeft})
			Expect(m.DidSelect()).To(BeTrue())
			Expect(m.SelectedID()).To(Equal("B"))

			items[1], items[2] = items[2], items[1]
			m.SetItems(items)
			Expect(m.Cursor()).To(Equal(2))
			Expect(m.SelectedID()).To(Equal("B"))
			Expect(m.YOffset()).To(Equal(6))
			m.SetItems(nil)
			send(&m, tea.MouseClickMsg{Button: tea.MouseLeft})
			Expect(send(&m, tea.KeyPressMsg{Code: tea.KeyEnter})).To(BeNil())
			Expect(m.SelectedID()).To(BeEmpty())
			Expect(strings.TrimSpace(m.View())).To(BeEmpty())
		})

		It("keeps the left edge visible and clickable after scrolling a wide header", func() {
			m := tiles.New()
			m.SetSize(16, 6)
			m.Focus()
			m.SetGroups([]tiles.Group{{Header: "A heading wider than the viewport", Items: []tiles.Tile{{ID: "a"}}}})
			send(&m, tea.MouseWheelMsg{Button: tea.MouseWheelDown, Mod: tea.ModShift})
			m.SetItems([]tiles.Tile{{ID: "a", TopLeft: " First ", Height: 3}, {ID: "b", TopLeft: " Second ", Height: 3}})
			lines := strings.Split(ansi.Strip(m.View()), "\n")
			Expect(lines).To(HaveLen(6))
			Expect(ansi.Cut(lines[0], 2, 7)).To(Equal("First"))
			Expect(ansi.Cut(lines[3], 2, 8)).To(Equal("Second"))
			send(&m, tea.MouseClickMsg{X: 0, Y: 3, Button: tea.MouseLeft})
			Expect(m.SelectedID()).To(Equal("b"))
		})
	})

	It("follows selection across groups and stays in the same group after removal", func() {
		m := tiles.New(tiles.WithMinWidth(10))
		m.SetSize(20, 10)
		m.Focus()
		a, b, c := tiles.Tile{ID: "a"}, tiles.Tile{ID: "b"}, tiles.Tile{ID: "c"}
		m.SetGroups([]tiles.Group{
			{ID: "one", Items: []tiles.Tile{a, b}},
			{ID: "two", Items: []tiles.Tile{c}},
		})
		send(&m, tea.KeyPressMsg{Code: tea.KeyRight})
		send(&m, tea.KeyPressMsg{Code: tea.KeyDown})
		Expect(m.SelectedID()).To(Equal("c"))
		m.SetGroups([]tiles.Group{{ID: "one", Items: []tiles.Tile{a, c}}, {ID: "two", Items: []tiles.Tile{b}}})
		Expect(m.GroupIndex()).To(Equal(0))
		Expect(m.Cursor()).To(Equal(1))
		Expect(m.SelectedID()).To(Equal("c"))
		m.SetGroups([]tiles.Group{{ID: "two", Items: []tiles.Tile{b}}, {ID: "one", Items: []tiles.Tile{a}}})
		Expect(m.SelectedID()).To(Equal("a"))
	})

	DescribeTable("reveals the selection after a resize following a no-op scroll", func(msg tea.Msg) {
		m := tiles.New(tiles.WithMinWidth(10))
		m.SetSize(20, 3)
		m.SetItems([]tiles.Tile{{ID: "a", TopLeft: " First "}, {ID: "b", TopLeft: " Second "}})
		m.Focus()
		m.Select("b")

		send(&m, msg)
		Expect(m.YOffset()).To(BeZero())
		m.SetSize(12, 3)
		Expect(m.SelectedID()).To(Equal("b"))
		Expect(m.View()).To(ContainSubstring("Second"))
	},
		Entry("after Page Down", tea.KeyPressMsg{Code: tea.KeyPgDown}),
		Entry("after wheel down", tea.MouseWheelMsg{Button: tea.MouseWheelDown}),
	)

	It("preserves manual scrolling through blocked moves until Home reselects the tile", func() {
		m := tiles.New()
		m.SetSize(18, 4)
		m.Focus()
		groups := []tiles.Group{{Header: "Jobs", Items: []tiles.Tile{
			{ID: "a", TopLeft: " Build ", Content: tiles.Text("one\ntwo\nthree\nfour\nfive\nsix")},
		}}}
		m.SetGroups(groups)
		send(&m, tea.KeyPressMsg{Code: tea.KeyPgDown})
		send(&m, tea.KeyPressMsg{Code: tea.KeyPgDown})
		offset := m.YOffset()
		for _, code := range []rune{tea.KeyLeft, tea.KeyRight, tea.KeyUp, tea.KeyDown, tea.KeyPgDown} {
			press := tea.KeyPressMsg{Code: code}
			send(&m, press)
			Expect(m.YOffset()).To(Equal(offset), "after %s", press)
			Expect(m.DidSelect()).To(BeFalse(), "after %s", press)
		}
		m.SetGroups(groups)
		Expect(m.YOffset()).To(Equal(offset))
		Expect(m.View()).To(ContainSubstring("six"))
		Expect(m.View()).NotTo(ContainSubstring("Build"))
		send(&m, tea.KeyPressMsg{Code: tea.KeyHome})
		Expect(m.DidSelect()).To(BeTrue())
		Expect(m.View()).To(ContainSubstring("Build"))
	})
})

// synctest needs the suite's *testing.T to run clicks on a virtual clock.
func describeActivation(t *testing.T) {
	Describe("Tile activation", func() {
		var m tiles.Model
		click := tea.MouseClickMsg{X: 16, Y: 4, Button: tea.MouseLeft}
		BeforeEach(func() {
			m = tiles.New(tiles.WithMinWidth(10), tiles.WithColumnGap(2))
			m.SetSize(22, 6)
			m.Origin = image.Pt(4, 3)
			m.SetGroups([]tiles.Group{{ID: "jobs", Header: "Active", Items: []tiles.Tile{{ID: "a"}, {ID: "b"}}}})
			m.Focus()
		})

		It("ignores interrupted and slow double-clicks", func() {
			synctest.Test(t, func(*testing.T) {
				defer GinkgoRecover()
				gap := tea.MouseClickMsg{X: 15, Y: 4, Button: tea.MouseLeft}
				for _, msg := range []tea.Msg{click, gap, click, tea.MouseMotionMsg{Button: tea.MouseLeft}, click} {
					Expect(send(&m, msg)).To(BeNil(), "after %v", msg)
					Expect(m.SelectedID()).To(Equal("b"))
				}
				synctest.Sleep(m.DoubleClickInterval + time.Millisecond)
				Expect(send(&m, click)).To(BeNil())
			})
		})

		It("sends the original group and tile IDs for double-click and Enter", func() {
			synctest.Test(t, func(*testing.T) {
				defer GinkgoRecover()
				Expect(send(&m, click)).To(BeNil())
				double := send(&m, click)
				enter := send(&m, tea.KeyPressMsg{Code: tea.KeyEnter})
				m.Select("a")
				for _, cmd := range []tea.Cmd{double, enter} {
					Expect(cmd).NotTo(BeNil())
					Expect(cmd()).To(Equal(tiles.ActivateMsg{GroupID: "jobs", ID: "b"}))
				}
			})
		})
	})
}
