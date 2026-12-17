package tiles

import "charm.land/bubbles/v2/key"

// KeyMap defines the grid controls and implements Bubbles' help.KeyMap.
type KeyMap struct {
	Left, Right, Up, Down key.Binding
	Next, Previous        key.Binding
	First, Last           key.Binding
	PageUp, PageDown      key.Binding
	Activate              key.Binding
}

// DefaultKeyMap supports arrow keys, Vim navigation and Tab cycling.
func DefaultKeyMap() KeyMap {
	bind := func(label, action string, keys ...string) key.Binding {
		return key.NewBinding(key.WithKeys(keys...), key.WithHelp(label, action))
	}
	return KeyMap{
		Left:     bind("←/h", "left", "left", "h"),
		Right:    bind("→/l", "right", "right", "l"),
		Up:       bind("↑/k", "up", "up", "k"),
		Down:     bind("↓/j", "down", "down", "j"),
		Next:     bind("tab", "next", "tab"),
		Previous: bind("shift+tab", "previous", "shift+tab"),
		First:    bind("home/g", "first", "home", "g"),
		Last:     bind("end/G", "last", "end", "G"),
		PageUp:   bind("pgup", "page up", "pgup"),
		PageDown: bind("pgdn", "page down", "pgdown"),
		Activate: bind("enter", "open", "enter"),
	}
}

func (k KeyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Left, k.Right, k.Up, k.Down, k.Activate}
}

func (k KeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Left, k.Right, k.Up, k.Down},
		{k.Next, k.Previous, k.First, k.Last},
		{k.PageUp, k.PageDown, k.Activate},
	}
}
