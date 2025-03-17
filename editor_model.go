package main

import (
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var baseStyle = lipgloss.NewStyle().
	BorderStyle(lipgloss.NormalBorder()).
	BorderForeground(lipgloss.Color("240"))

type EditorModel struct {
	document Document
	table    table.Model
	ready    bool
}

func initEditorModal(document Document) *EditorModel {
	cols := make([]table.Column, len(document.columns))
	for i, col := range document.columns {

		cols[i] = table.Column{
			Title: col,
			Width: len(col),
		}
	}

	rows := make([]table.Row, document.rowCount)
	for i, row := range document.rows {
		rows[i] = table.Row(row)
	}

	t := table.New(
		table.WithColumns(cols),
		table.WithRows(rows),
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
		document: document,
		table:    t,
	}
}

func (m EditorModel) Init() tea.Cmd {
	return nil
}

func (m EditorModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		cmd  tea.Cmd
		cmds []tea.Cmd
	)

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		if !m.ready {
			m.table.SetWidth(msg.Width)
			m.table.SetHeight(msg.Height)

			m.ready = true
		} else {
			m.table.SetWidth(msg.Width)
			m.table.SetHeight(msg.Height)
		}
	}

	m.table, cmd = m.table.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m EditorModel) View() string {
	if !m.ready {
		return ""
	}

	return baseStyle.Render(m.table.View())
}
