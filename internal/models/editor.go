package models

import (
	"ceesve/internal/document"
	"ceesve/internal/table"

	tea "charm.land/bubbletea/v2"
	lipgloss "charm.land/lipgloss/v2"
)

var baseStyle = lipgloss.NewStyle().
	BorderStyle(lipgloss.NormalBorder()).
	BorderForeground(lipgloss.Color("240"))

type EditorModel struct {
	document document.Document
	table    table.Model
	ready    bool
}

func InitEditor(d document.Document) *EditorModel {
	cols := make([]*table.Column, len(d.Columns))
	for i, col := range d.Columns {

		cols[i] = &table.Column{
			Title:        col,
			Width:        len(col),
			InitialWidth: len(col),
		}
	}

	t := table.New(
		table.WithColumns(cols),
		table.WithRows(d.Rows, cols),
		table.WithFocused(true),
	)

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(false)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57")).
		Bold(false)
	t.SetStyles(s)

	return &EditorModel{
		document: d,
		table:    t,
	}
}

func (m EditorModel) Init() tea.Cmd {
	return nil
}

func (m EditorModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		cmd         tea.Cmd
		cmds        []tea.Cmd
		paddingSize = 2
	)

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		if !m.ready {
			m.table.SetWidth(msg.Width - paddingSize)
			m.table.SetHeight(msg.Height - paddingSize)

			m.ready = true
		} else {
			m.table.SetWidth(msg.Width - paddingSize)
			m.table.SetHeight(msg.Height - paddingSize)
		}
	}

	m.table, cmd = m.table.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m EditorModel) View() tea.View {
	var v tea.View
	v.AltScreen = true

	if m.ready {
		v.SetContent(baseStyle.Render(m.table.View()))
	}

	return v
}
