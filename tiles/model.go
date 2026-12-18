package tiles

import (
	"image"
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// Group starts a fresh row of tiles. Header and Footer are optional styled
// lines outside the click targets. Use stable IDs for groups and tiles.
type Group struct {
	ID             string
	Header, Footer string
	Items          []Tile
}

// ActivateMsg identifies the tile at the time of Enter or a double-click.
type ActivateMsg struct {
	GroupID string
	ID      string
}

// Model is a Bubble Tea component. Create it with New, set its size and
// items, and call Focus to enable keyboard and mouse input.
type Model struct {
	KeyMap              KeyMap
	Origin              image.Point   // Top-left cell in terminal coordinates.
	WrapRows            bool          // Left/right can cross rows within a group.
	MouseWheelAnywhere  bool          // Accept wheel events outside the grid.
	DoubleClickInterval time.Duration // Zero disables double-click activation.

	grid          Grid
	viewport      viewport.Model
	groups        []Group
	layouts       []groupLayout
	group, cursor int
	focused       bool
	didSelect     bool
	manualScroll  bool
	rowHeight     int
	first         int // First visible item when paging by whole rows.
	lastClick     string
	clickedAt     time.Time
}

type groupLayout struct {
	top int
	Layout
}

// Option configures a grid at construction time.
type Option func(*Model)

// WithMinWidth enables responsive columns with the given minimum tile width.
func WithMinWidth(width int) Option {
	return func(m *Model) { m.grid.MinWidth = width }
}

// WithAspectRatio sizes columns using [Grid.SetAspectRatio]. All groups
// share the same column widths, even when their tiles have different heights.
func WithAspectRatio(referenceHeight int, minRatio, maxRatio float64) Option {
	return func(m *Model) { m.grid.SetAspectRatio(referenceHeight, minRatio, maxRatio) }
}

// WithColumnGap sets the number of cells between columns.
func WithColumnGap(gap int) Option {
	return func(m *Model) { m.grid.ColumnGap = gap }
}

// WithRowGap sets the number of lines between rows within a group.
func WithRowGap(gap int) Option {
	return func(m *Model) { m.grid.RowGap = gap }
}

// New returns an unfocused grid with one column by default.
func New(opts ...Option) Model {
	m := Model{
		KeyMap: DefaultKeyMap(), viewport: viewport.New(),
		DoubleClickInterval: 400 * time.Millisecond,
	}
	// A wide group heading must not let Shift+wheel pan the tile columns.
	m.viewport.SetHorizontalStep(0)
	for _, opt := range opts {
		opt(&m)
	}
	return m
}

// Init requests the terminal colors used for the selection background.
// Hosts that request the colors themselves can forward the replies to Update.
func (m Model) Init() tea.Cmd {
	return tea.Batch(tea.RequestBackgroundColor, tea.RequestForegroundColor)
}

// ClearTerminalColors discards the cached foreground and background colors.
// The selection border marks the selection while the host requests fresh colors.
func (m *Model) ClearTerminalColors() {
	m.grid.Theme.Background, m.grid.Theme.Foreground = nil, nil
	m.render(true)
}

func (m *Model) Focus()       { m.focused = true }
func (m *Model) Blur()        { m.focused, m.lastClick = false, "" }
func (m Model) Focused() bool { return m.focused }
func (m Model) Width() int    { return m.viewport.Width() }
func (m Model) Height() int   { return m.viewport.Height() }

// Measure returns the column and tile widths for a proposed grid width.
func (m Model) Measure(width int) Metrics { return m.grid.Measure(width) }

// SetSize sets the available space in terminal cells, excluding surrounding UI.
func (m *Model) SetSize(width, height int) {
	m.setSize(width, height)
	m.render(false)
}

// SetSizeAndGroups reflows width-dependent groups in one pass so an
// intermediate layout cannot clamp the viewport's scroll position.
func (m *Model) SetSizeAndGroups(width, height int, groups []Group) {
	m.setSize(width, height)
	m.SetGroups(groups)
}

func (m *Model) setSize(width, height int) {
	m.lastClick = ""
	m.viewport.SetWidth(max(0, width))
	m.viewport.SetHeight(max(0, height))
}

// SetItems replaces the tiles, retaining selection by unique, nonempty ID.
// Uniform fixed-height tiles page in whole rows when at least one row fits.
// Otherwise the viewport scrolls independently, even within a tall tile.
func (m *Model) SetItems(items []Tile) {
	var height int
	if len(items) > 0 {
		height = items[0].Height
		for _, t := range items[1:] {
			if t.Height != height {
				height = 0
				break
			}
		}
	}
	m.setGroups([]Group{{Items: items}}, height)
}

// SetGroups replaces the content with separately wrapped groups sharing one
// scrollable viewport. Empty groups are omitted. Tile IDs must be unique
// across groups so selection can follow a tile that changes groups.
func (m *Model) SetGroups(groups []Group) {
	m.setGroups(groups, 0)
}

func (m *Model) setGroups(groups []Group, rowHeight int) {
	id := m.SelectedID()
	var groupID string
	if len(m.groups) > 0 {
		groupID = m.groups[m.group].ID
	}
	m.groups = make([]Group, 0, len(groups))
	m.rowHeight = rowHeight
	for _, g := range groups {
		if len(g.Items) > 0 {
			g.Items = slices.Clone(g.Items)
			m.groups = append(m.groups, g)
		}
	}
	if len(m.groups) == 0 {
		m.group, m.cursor, m.first = 0, 0, 0
		m.manualScroll, m.lastClick = false, ""
	} else if !m.moveToID(id) {
		// If the tile disappeared, stay in the same group where possible.
		for i, g := range m.groups {
			if g.ID == groupID {
				m.group = i
				break
			}
		}
		m.group = min(m.group, len(m.groups)-1)
		m.cursor = min(m.cursor, len(m.groups[m.group].Items)-1)
		m.lastClick = ""
	}
	m.render(false)
}

// GroupIndex is the selected group's index among nonempty groups.
func (m Model) GroupIndex() int { return m.group }

// Cursor is the zero-based item index within the selected group.
func (m Model) Cursor() int { return m.cursor }

// DidSelect reports whether the last Update selected a tile by keyboard or
// mouse, including an explicit selection of the already selected tile.
func (m Model) DidSelect() bool { return m.didSelect }

// SelectedID is empty when there are no tiles.
func (m Model) SelectedID() string {
	if len(m.groups) == 0 {
		return ""
	}
	return m.groups[m.group].Items[m.cursor].ID
}

// Select reveals the tile with this ID and reports whether it was found.
func (m *Model) Select(id string) bool {
	if !m.moveToID(id) {
		return false
	}
	m.lastClick, m.manualScroll = "", false
	m.render(false)
	return true
}

func (m *Model) moveToID(id string) bool {
	for i, g := range m.groups {
		for j, t := range g.Items {
			if t.ID == id {
				m.group, m.cursor = i, j
				return true
			}
		}
	}
	return false
}

// View renders the component within its assigned width and height.
func (m Model) View() string { return m.viewport.View() }

// YOffset returns the number of content lines above the visible area.
func (m Model) YOffset() int {
	return m.viewport.YOffset() + m.first/m.Measure(m.Width()).Columns*(m.rowHeight+m.grid.rowGap())
}

func (m Model) pageRows() int {
	if m.rowHeight <= 0 {
		return 0
	}
	gap := m.grid.rowGap()
	return (m.Height() + gap) / (m.rowHeight + gap)
}

func lastTopRow(count, columns, rows int) int {
	return max(0, (count-1)/columns+1-rows)
}

// The same layouts drive both the visible frame and mouse hit testing.
func (m *Model) render(keepOffset bool) {
	m.layouts = nil
	if len(m.groups) == 0 {
		m.viewport.SetContent("")
		return
	}
	if m.Width() == 0 || m.Height() == 0 {
		return
	}
	selected := m.SelectedID()
	if rows := m.pageRows(); rows > 0 {
		items, cols := m.groups[0].Items, m.Measure(m.Width()).Columns
		top := min(m.first/cols, m.cursor/cols, lastTopRow(len(items), cols, rows))
		m.first = max(top, m.cursor/cols-rows+1) * cols
		visible := items[m.first:min(len(items), m.first+rows*cols)]
		layout := m.grid.Layout(m.Width(), visible, selected)
		m.layouts = []groupLayout{{Layout: layout}}
		m.viewport.SetContent(layout.Render())
		m.manualScroll = false
		return
	}

	m.first = 0
	m.renderGroups(selected, keepOffset || m.manualScroll)
}

func (m *Model) renderGroups(selected string, keepOffset bool) {
	var blocks []string
	var y int
	var bounds image.Rectangle
	appendBlock := func(s string) {
		blocks = append(blocks, s)
		y += lipgloss.Height(s)
	}
	for i, group := range m.groups {
		if i > 0 {
			appendBlock("")
		}
		if group.Header != "" {
			appendBlock(group.Header)
		}
		layout := m.grid.Layout(m.Width(), group.Items, selected)
		m.layouts = append(m.layouts, groupLayout{top: y, Layout: layout})
		if i == m.group {
			bounds = layout.SelectedBounds().Add(image.Pt(0, y))
		}
		appendBlock(layout.Render())
		if group.Footer != "" {
			appendBlock(group.Footer)
		}
	}
	m.viewport.SetContent(strings.Join(blocks, "\n"))
	if keepOffset {
		return
	}
	offset, height := m.viewport.YOffset(), m.Height()
	switch {
	case bounds.Dy() > height:
		// Keep the heading of a tall tile, with at most one line above it.
		if bounds.Min.Y < offset || bounds.Min.Y >= offset+min(2, height) {
			m.viewport.SetYOffset(bounds.Min.Y)
		}
	case bounds.Min.Y < offset:
		m.viewport.SetYOffset(bounds.Min.Y)
	case bounds.Max.Y > offset+height:
		m.viewport.SetYOffset(bounds.Max.Y - height)
	}
}
