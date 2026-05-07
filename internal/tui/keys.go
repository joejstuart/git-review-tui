package tui

import "github.com/charmbracelet/bubbles/key"

type keyMap struct {
	NextCommit key.Binding
	PrevCommit key.Binding
	ToggleChat key.Binding
	FocusChat  key.Binding
	FocusDiff  key.Binding
	Quit       key.Binding
	Send       key.Binding
	Cancel     key.Binding
	Select     key.Binding
	Search     key.Binding
}

var keys = keyMap{
	NextCommit: key.NewBinding(
		key.WithKeys("right", "l"),
		key.WithHelp("→/l", "next"),
	),
	PrevCommit: key.NewBinding(
		key.WithKeys("left", "h"),
		key.WithHelp("←/h", "prev"),
	),
	ToggleChat: key.NewBinding(
		key.WithKeys("tab"),
		key.WithHelp("tab", "toggle chat"),
	),
	FocusChat: key.NewBinding(
		key.WithKeys("/"),
		key.WithHelp("/", "chat"),
	),
	FocusDiff: key.NewBinding(
		key.WithKeys("esc"),
		key.WithHelp("esc", "diff"),
	),
	Quit: key.NewBinding(
		key.WithKeys("q", "ctrl+c"),
		key.WithHelp("q", "quit"),
	),
	Send: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "send"),
	),
	Cancel: key.NewBinding(
		key.WithKeys("ctrl+c"),
		key.WithHelp("ctrl+c", "cancel"),
	),
	Select: key.NewBinding(
		key.WithKeys("v"),
		key.WithHelp("v", "select"),
	),
	Search: key.NewBinding(
		key.WithKeys("?"),
		key.WithHelp("?", "search"),
	),
}
