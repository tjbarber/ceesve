package table

import (
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/viewport"
	"github.com/charmbracelet/lipgloss"
)

type Cell struct {
	Value  string
	Column *Column
}

type Row []Cell

type Column struct {
	Title        string
	Width        int
	InitialWidth int
}

type Cursor struct {
	rowIdx int
	colIdx int
}

type Model struct {
	KeyMap KeyMap
	Help   help.Model

	cols                []*Column
	rows                []Row
	focusedCell         Cell
	expandingColumn     bool
	expandedColumnIndex int

	cursor Cursor
	focus  bool
	styles Styles

	viewport viewport.Model

	start int
	end   int

	contentWidth int
}

type KeyMap struct {
	RowUp              key.Binding
	RowDown            key.Binding
	ColLeft            key.Binding
	ColRight           key.Binding
	PageUp             key.Binding
	PageDown           key.Binding
	HalfPageUp         key.Binding
	HalfPageDown       key.Binding
	ToggleExpandColumn key.Binding
	GotoTop            key.Binding
	GotoBottom         key.Binding
	GotoStart          key.Binding
	GotoEnd            key.Binding
}

type Styles struct {
	Header   lipgloss.Style
	Cell     lipgloss.Style
	Selected lipgloss.Style
}

// Option is used to set options in New. For example:
//
//	table := New(WithColumns([]Column{{Title: "ID", Width: 10}}))
type Option func(*Model)
