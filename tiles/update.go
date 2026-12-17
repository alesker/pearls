package tiles

import (
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

// Update handles input and terminal messages. Forward WindowSizeMsg for a
// full-screen grid, or call SetSize yourself when embedding it in a layout.
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	m.didSelect = false
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.SetSize(msg.Width, msg.Height)
		return m, nil
	case tea.ColorProfileMsg:
		m.grid.Theme.Profile = msg.Profile
	case tea.BackgroundColorMsg:
		m.grid.Theme.Background = msg.Color
	case tea.ForegroundColorMsg:
		m.grid.Theme.Foreground = msg.Color
	default:
		if !m.focused || len(m.groups) == 0 || m.Width() == 0 || m.Height() == 0 {
			return m, nil
		}
		cmd := m.input(msg)
		return m, cmd
	}
	m.render(true)
	return m, nil
}

func (m *Model) input(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		m.lastClick = ""
		return m.keyPress(msg)
	case tea.PasteMsg:
		m.lastClick = ""
	case tea.MouseMotionMsg:
		if msg.Button == tea.MouseLeft {
			m.lastClick = ""
		}
	case tea.MouseClickMsg:
		previous := m.lastClick
		m.lastClick = ""
		if msg.Button != tea.MouseLeft || !m.contains(msg.Mouse()) {
			return nil
		}
		x := msg.X - m.Origin.X
		y := msg.Y - m.Origin.Y + m.viewport.YOffset()
		for _, layout := range m.layouts {
			id, hit := layout.Hit(x, y-layout.top)
			if !hit {
				continue
			}
			now := time.Now()
			m.didSelect = m.moveToID(id)
			m.render(true)
			if m.DoubleClickInterval > 0 && previous == id && now.Sub(m.clickedAt) <= m.DoubleClickInterval {
				return m.activate()
			}
			m.lastClick, m.clickedAt = id, now
			break
		}
	case tea.MouseWheelMsg:
		m.lastClick = ""
		if !m.MouseWheelAnywhere && !m.contains(msg.Mouse()) {
			return nil
		}
		if msg.Button != tea.MouseWheelUp && msg.Button != tea.MouseWheelDown {
			return nil
		}
		if rows := m.pageRows(); rows > 0 {
			m.scrollRow(msg.Button, rows)
			return nil
		}
		offset := m.viewport.YOffset()
		var cmd tea.Cmd
		m.viewport, cmd = m.viewport.Update(msg)
		m.manualScroll = m.manualScroll || m.viewport.YOffset() != offset
		return cmd
	}
	return nil
}

func (m *Model) scrollRow(button tea.MouseButton, rows int) {
	delta := 1
	if button == tea.MouseWheelUp {
		delta = -1
	}
	cols, count := m.Measure(m.Width()).Columns, len(m.groups[0].Items)
	top := min(max(0, m.first/cols+delta), lastTopRow(count, cols, rows))
	m.first = top * cols
	cursor := min(max(m.first, m.cursor), count-1, m.first+rows*cols-1)
	m.didSelect = cursor != m.cursor
	m.cursor = cursor
	m.render(false)
}

func (m Model) contains(mouse tea.Mouse) bool {
	x, y := mouse.X-m.Origin.X, mouse.Y-m.Origin.Y
	return x >= 0 && x < m.Width() && y >= 0 && y < m.Height()
}

func (m Model) activate() tea.Cmd {
	msg := ActivateMsg{GroupID: m.groups[m.group].ID, ID: m.SelectedID()}
	return func() tea.Msg { return msg }
}

func (m *Model) keyPress(msg tea.KeyPressMsg) tea.Cmd {
	k := m.KeyMap
	selected := true
	switch {
	case key.Matches(msg, k.Activate):
		return m.activate()
	case key.Matches(msg, k.Left):
		selected = m.horizontal(-1)
	case key.Matches(msg, k.Right):
		selected = m.horizontal(1)
	case key.Matches(msg, k.Up):
		selected = m.vertical(-1)
	case key.Matches(msg, k.Down):
		selected = m.vertical(1)
	case key.Matches(msg, k.Next):
		m.cycle(1)
	case key.Matches(msg, k.Previous):
		m.cycle(-1)
	case key.Matches(msg, k.First):
		m.group, m.cursor = 0, 0
	case key.Matches(msg, k.Last):
		m.group = len(m.groups) - 1
		m.cursor = len(m.groups[m.group].Items) - 1
	case key.Matches(msg, k.PageDown, k.PageUp):
		direction := 1
		if key.Matches(msg, k.PageUp) {
			direction = -1
		}
		if rows := m.pageRows(); rows > 0 {
			selected = m.vertical(direction * rows)
		} else {
			offset := m.viewport.YOffset()
			m.viewport.SetYOffset(offset + direction*m.Height())
			m.manualScroll = m.manualScroll || m.viewport.YOffset() != offset
			return nil
		}
	default:
		return nil
	}
	if selected {
		m.didSelect, m.manualScroll = true, false
		m.render(false)
	}
	return nil
}

func (m *Model) horizontal(dx int) bool {
	previous := m.cursor
	count := len(m.groups[m.group].Items)
	if m.WrapRows {
		m.cursor = min(max(0, m.cursor+dx), count-1)
	} else {
		m.cursor = m.Measure(m.Width()).Move(m.cursor, count, dx, 0)
	}
	return m.cursor != previous
}

func (m *Model) vertical(dy int) bool {
	size := m.Measure(m.Width())
	next := size.Move(m.cursor, len(m.groups[m.group].Items), 0, dy)
	if next != m.cursor {
		m.cursor = next
		return true
	}
	if m.group+dy < 0 || m.group+dy >= len(m.groups) {
		return false
	}
	// Continue into the adjacent group at the same column, if it exists.
	m.group += dy
	last := len(m.groups[m.group].Items) - 1
	m.cursor %= size.Columns
	if dy < 0 {
		m.cursor += last - last%size.Columns
	}
	m.cursor = min(m.cursor, last)
	return true
}

func (m *Model) cycle(direction int) {
	m.cursor += direction
	switch {
	case m.cursor < 0:
		m.group = (m.group + len(m.groups) - 1) % len(m.groups)
		m.cursor = len(m.groups[m.group].Items) - 1
	case m.cursor >= len(m.groups[m.group].Items):
		m.group = (m.group + 1) % len(m.groups)
		m.cursor = 0
	}
}
