package tui

import "charm.land/bubbles/v2/key"

// KeyMap defines all interactive key bindings for the TUI.
type KeyMap struct {
	Up        key.Binding
	Down      key.Binding
	Left      key.Binding
	Right     key.Binding
	Tab       key.Binding
	Back      key.Binding
	NextEntry key.Binding
	PrevEntry key.Binding
	Enter     key.Binding
	Search    key.Binding
	Grep      key.Binding
	AddKV     key.Binding
	Query     key.Binding
	Filters   key.Binding
	Clear     key.Binding
	Case      key.Binding
	Invert    key.Binding
	Export    key.Binding
	Help      key.Binding
	Escape    key.Binding
	Delete    key.Binding
	Quit      key.Binding
}

func defaultKeyMap() KeyMap {
	return KeyMap{
		Up:        key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
		Down:      key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
		Left:      key.NewBinding(key.WithKeys("left", "h"), key.WithHelp("←/h", "left pane")),
		Right:     key.NewBinding(key.WithKeys("right", "l"), key.WithHelp("→/l", "right pane")),
		Tab:       key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "logs/frequency")),
		Back:      key.NewBinding(key.WithKeys("esc", "backspace"), key.WithHelp("esc/bksp", "back")),
		NextEntry: key.NewBinding(key.WithKeys("n", "right"), key.WithHelp("n/→", "next entry")),
		PrevEntry: key.NewBinding(key.WithKeys("p", "left"), key.WithHelp("p/←", "prev entry")),
		Enter:     key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "detail/apply")),
		Search:    key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "search")),
		Grep:      key.NewBinding(key.WithKeys("g"), key.WithHelp("g", "regex grep")),
		AddKV:     key.NewBinding(key.WithKeys("="), key.WithHelp("=", "key=value filter")),
		Query:     key.NewBinding(key.WithKeys(":"), key.WithHelp(":", "query DSL")),
		Filters:   key.NewBinding(key.WithKeys("f"), key.WithHelp("f", "focus filters")),
		Clear:     key.NewBinding(key.WithKeys("c"), key.WithHelp("c", "reset filters")),
		Case:      key.NewBinding(key.WithKeys("i"), key.WithHelp("i", "case sensitivity")),
		Invert:    key.NewBinding(key.WithKeys("v"), key.WithHelp("v", "invert match")),
		Export:    key.NewBinding(key.WithKeys("e"), key.WithHelp("e", "export")),
		Help:      key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
		Escape:    key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "close/back")),
		Delete:    key.NewBinding(key.WithKeys("x", "delete", "backspace"), key.WithHelp("x", "remove")),
		Quit:      key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
	}
}
