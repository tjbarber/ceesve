package table

import (
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"
)

// ShortHelp implements the KeyMap interface.
func (km KeyMap) ShortHelp() []key.Binding {
	return []key.Binding{km.RowUp, km.RowDown}
}

// FullHelp implements the KeyMap interface.
func (km KeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{km.RowUp, km.RowDown, km.GotoTop, km.GotoBottom},
		{km.PageUp, km.PageDown, km.HalfPageUp, km.HalfPageDown},
	}
}

// DefaultKeyMap returns a default set of keybindings.
func DefaultKeyMap() KeyMap {
	const spacebar = " "
	return KeyMap{
		RowUp: key.NewBinding(
			key.WithKeys("up", "k"),
			key.WithHelp("↑/k", "up"),
		),
		RowDown: key.NewBinding(
			key.WithKeys("down", "j"),
			key.WithHelp("↓/j", "down"),
		),
		ColLeft: key.NewBinding(
			key.WithKeys("left", "h"),
			// TODO: Use proper ASCII characters here
			key.WithHelp("h", "left"),
		),
		ColRight: key.NewBinding(
			key.WithKeys("right", "l"),
			// TODO: Use proper ASCII characters here
			key.WithHelp("l", "right"),
		),
		PageUp: key.NewBinding(
			key.WithKeys("b", "pgup"),
			key.WithHelp("b/pgup", "page up"),
		),
		PageDown: key.NewBinding(
			key.WithKeys("f", "pgdown", spacebar),
			key.WithHelp("f/pgdn", "page down"),
		),
		HalfPageUp: key.NewBinding(
			key.WithKeys("u", "ctrl+u"),
			key.WithHelp("u", "½ page up"),
		),
		HalfPageDown: key.NewBinding(
			key.WithKeys("d", "ctrl+d"),
			key.WithHelp("d", "½ page down"),
		),
		ToggleExpandColumn: key.NewBinding(
			key.WithKeys("e"),
			key.WithHelp("e", "expand cell"),
		),
		GotoTop: key.NewBinding(
			key.WithKeys("home", "g"),
			key.WithHelp("g/home", "go to start"),
		),
		GotoBottom: key.NewBinding(
			key.WithKeys("end", "G"),
			key.WithHelp("G/end", "go to end"),
		),
		GotoStart: key.NewBinding(
			key.WithKeys("0"),
			key.WithHelp("0", "go to beginning of row"),
		),
		GotoEnd: key.NewBinding(
			key.WithKeys("$"),
			key.WithHelp("$", "go to end of row"),
		),
	}
}

// DefaultStyles returns a set of default style definitions for this table.
func DefaultStyles() Styles {
	return Styles{
		Selected: lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212")),
		Header:   lipgloss.NewStyle().Bold(true).Padding(0, 1),
		Cell:     lipgloss.NewStyle().Padding(0, 1),
	}
}

// SetStyles sets the table styles.
func (m *Model) SetStyles(s Styles) {
	m.styles = s
	m.UpdateViewport()
}

// New creates a new model for the table widget.
func New(opts ...Option) Model {
	m := Model{
		viewport: viewport.New(0, 20), //nolint:mnd

		KeyMap: DefaultKeyMap(),
		Help:   help.New(),
		styles: DefaultStyles(),
	}

	for _, opt := range opts {
		opt(&m)
	}

	// TODO: Need to think about empty files
	m.cursor = Cursor{0, 0}

	m.contentWidth = m.widthOfCols()
	m.UpdateViewport()

	return m
}

// WithColumns sets the table columns (headers).
func WithColumns(cols []*Column) Option {
	return func(m *Model) {
		m.cols = cols
	}
}

// WithRows sets the table rows (data).
func WithRows(rows [][]string, cols []*Column) Option {
	return func(m *Model) {
		r := []Row{}

		for _, row := range rows {
			cells := []Cell{}
			for colIdx, value := range row {
				cell := Cell{
					Value:  value,
					Column: m.cols[colIdx],
				}

				cells = append(cells, cell)
			}

			r = append(r, cells)
		}

		m.rows = r
	}
}

// WithHeight sets the height of the table.
func WithHeight(h int) Option {
	return func(m *Model) {
		m.viewport.Height = h - lipgloss.Height(m.headersView())
	}
}

// WithWidth sets the width of the table.
func WithWidth(w int) Option {
	return func(m *Model) {
		m.viewport.Width = w
	}
}

// WithFocused sets the focus state of the table.
func WithFocused(f bool) Option {
	return func(m *Model) {
		m.focus = f
	}
}

// WithStyles sets the table styles.
func WithStyles(s Styles) Option {
	return func(m *Model) {
		m.styles = s
	}
}

// WithKeyMap sets the key map.
func WithKeyMap(km KeyMap) Option {
	return func(m *Model) {
		m.KeyMap = km
	}
}

// Update is the Bubble Tea update loop.
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	if !m.focus {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.KeyMap.RowUp):
			m.MoveRowUp(1)
		case key.Matches(msg, m.KeyMap.RowDown):
			m.MoveRowDown(1)
		case key.Matches(msg, m.KeyMap.ColLeft):
			m.MoveColLeft(1)
		case key.Matches(msg, m.KeyMap.ColRight):
			m.MoveColRight(1)
		case key.Matches(msg, m.KeyMap.GotoEnd):
			m.MoveColRight(len(m.cols) - m.cursor.colIdx)
		case key.Matches(msg, m.KeyMap.GotoStart):
			m.MoveColLeft(m.cursor.colIdx)
		case key.Matches(msg, m.KeyMap.PageUp):
			m.MoveRowUp(m.viewport.Height)
		case key.Matches(msg, m.KeyMap.PageDown):
			m.MoveRowDown(m.viewport.Height)
		case key.Matches(msg, m.KeyMap.HalfPageUp):
			m.MoveRowUp(m.viewport.Height / 2) //nolint:mnd
		case key.Matches(msg, m.KeyMap.HalfPageDown):
			m.MoveRowDown(m.viewport.Height / 2) //nolint:mnd
		case key.Matches(msg, m.KeyMap.ToggleExpandColumn):
			m.ToggleExpandColumn()
		case key.Matches(msg, m.KeyMap.GotoTop):
			m.GotoTop()
		case key.Matches(msg, m.KeyMap.GotoBottom):
			m.GotoBottom()
		}
	}

	return m, nil
}

// Focused returns the focus state of the table.
func (m Model) Focused() bool {
	return m.focus
}

// Focus focuses the table, allowing the user to move around the rows and
// interact.
func (m *Model) Focus() {
	m.focus = true
	m.UpdateViewport()
}

// Blur blurs the table, preventing selection or movement.
func (m *Model) Blur() {
	m.focus = false
	m.UpdateViewport()
}

// View renders the component.
func (m Model) View() string {
	return m.headersView() + "\n" + m.viewport.View()
}

// HelpView is a helper method for rendering the help menu from the keymap.
// Note that this view is not rendered by default and you must call it
// manually in your application, where applicable.
func (m Model) HelpView() string {
	return m.Help.View(m.KeyMap)
}

// UpdateViewport updates the list content based on the previously defined
// columns and rows.
func (m *Model) UpdateViewport() {
	renderedRows := make([]string, 0, len(m.rows))
	// renderedRows = append(renderedRows, m.headersView())

	// Render only rows from: m.cursor-m.viewport.Height to: m.cursor+m.viewport.Height
	// Constant runtime, independent of number of rows in a table.
	// Limits the number of renderedRows to a maximum of 2*m.viewport.Height
	//
	// TODO: We should probably implement this for columns as well
	if m.cursor.rowIdx >= 0 {
		m.start = clamp(m.cursor.rowIdx-m.viewport.Height, 0, m.cursor.rowIdx)
	} else {
		m.start = 0
	}
	m.end = clamp(m.cursor.rowIdx+m.viewport.Height, m.cursor.rowIdx, len(m.rows))
	for i := m.start; i < m.end; i++ {
		renderedRows = append(renderedRows, m.renderRow(i))
	}

	m.viewport.SetContent(
		lipgloss.JoinVertical(lipgloss.Left, renderedRows...),
	)
}

// SelectedRow returns the selected row.
// You can cast it to your own implementation.
func (m Model) SelectedRow() Row {
	if m.cursor.rowIdx < 0 || m.cursor.rowIdx >= len(m.rows) {
		return nil
	}

	return m.rows[m.cursor.rowIdx]
}

// Rows returns the current rows.
func (m Model) Rows() []Row {
	return m.rows
}

// Columns returns the current columns.
func (m Model) Columns() []*Column {
	return m.cols
}

// SetRows sets a new rows state.
func (m *Model) SetRows(r []Row) {
	m.rows = r
	m.UpdateViewport()
}

func CreateColumn(title string, width int) Column {
	return Column{
		Title:        title,
		Width:        width,
		InitialWidth: width,
	}
}

func (m *Model) ResetColumnWidths() {
	m.resetExpandingColumn()
	for _, col := range m.cols {
		col.Width = col.InitialWidth
	}
}

func (m *Model) resetExpandingColumn() {
	m.expandingColumn = false
	m.expandedColumnIndex = 0
}

func (m *Model) AdjustColumnWidth() {
	// TODO: This is a horrible implementation and I'm ashamed of myself
	// What I should do eventually is hold onto the previous cursor position
	// and the current cursor position and do some logic there
	if m.expandedColumnIndex == m.cursor.colIdx {
		m.ToggleExpandColumn()
	} else {
		m.ResetColumnWidths()
	}
}

func (m *Model) ToggleExpandColumn() {
	if m.expandingColumn && m.cursor.colIdx != m.expandedColumnIndex {
		m.ResetColumnWidths()
	} else {
		m.ExpandColumn()
	}
}

func (m *Model) ExpandColumn() {
	row := m.rows[m.cursor.rowIdx]
	cell := row[m.cursor.colIdx]
	cellValueLen := len(cell.Value)

	if cellValueLen > cell.Column.Width {
		cell.Column.Width = len(cell.Value)
		m.expandingColumn = true
		m.expandedColumnIndex = m.cursor.colIdx
		m.UpdateViewport()
	}
}

// SetColumns sets a new columns state.
func (m *Model) SetColumns(c []*Column) {
	m.cols = c
	m.UpdateViewport()
}

func (m *Model) SetWidth(w int) {
	m.viewport.Width = w
	m.UpdateViewport()
}

// SetWidthToFitContent sets the width of the viewport of the table
// to the width of the content, while taking lipgloss padding into account
func (m *Model) SetWidthToFitContent() {
	horizontalPadding := m.styles.Cell.GetHorizontalPadding()
	width := 0

	for _, col := range m.cols {
		width += col.Width + horizontalPadding
	}

	m.viewport.Width = width
	m.UpdateViewport()
}

// SetHeight sets the height of the viewport of the table.
func (m *Model) SetHeight(h int) {
	m.viewport.Height = h - lipgloss.Height(m.headersView())
	m.UpdateViewport()
}

// Height returns the viewport height of the table.
func (m Model) Height() int {
	return m.viewport.Height
}

// Width returns the viewport width of the table.
func (m Model) Width() int {
	return m.viewport.Width
}

// Cursor returns the index of the selected row.
func (m Model) Cursor() int {
	return m.cursor.rowIdx
}

// SetCursor sets the cursor position in the table.
func (m *Model) SetCursor(n int) {
	m.cursor.rowIdx = clamp(n, 0, len(m.rows)-1)
	m.UpdateViewport()
}

// MoveRowUp moves the selection up by any number of rows.
// It can not go above the first row.
func (m *Model) MoveRowUp(n int) {
	m.cursor.rowIdx = clamp(m.cursor.rowIdx-n, 0, len(m.rows)-1)
	switch {
	case m.start == 0:
		m.viewport.SetYOffset(clamp(m.viewport.YOffset, 0, m.cursor.rowIdx))
	case m.start < m.viewport.Height:
		m.viewport.YOffset = (clamp(clamp(m.viewport.YOffset+n, 0, m.cursor.rowIdx), 0, m.viewport.Height))
	case m.viewport.YOffset >= 1:
		m.viewport.YOffset = clamp(m.viewport.YOffset+n, 1, m.viewport.Height)
	}

	m.AdjustColumnWidth()
	m.UpdateViewport()
}

// MoveRowDown moves the selection down by any number of rows.
// It can not go below the last row.
func (m *Model) MoveRowDown(n int) {
	m.cursor.rowIdx = clamp(m.cursor.rowIdx+n, 0, len(m.rows)-1)

	m.AdjustColumnWidth()
	m.UpdateViewport()

	switch {
	case m.end == len(m.rows) && m.viewport.YOffset > 0:
		m.viewport.SetYOffset(clamp(m.viewport.YOffset-n, 1, m.viewport.Height))
	case m.cursor.rowIdx > (m.end-m.start)/2 && m.viewport.YOffset > 0:
		m.viewport.SetYOffset(clamp(m.viewport.YOffset-n, 1, m.cursor.rowIdx))
	case m.viewport.YOffset > 1:
	case m.cursor.rowIdx > m.viewport.YOffset+m.viewport.Height-1:
		m.viewport.SetYOffset(clamp(m.viewport.YOffset+1, 0, 1))
	}
}

func (m *Model) MoveColLeft(n int) {
	m.cursor.colIdx = clamp(m.cursor.colIdx-n, 0, len(m.cols)-1)

	if m.cursor.colIdx < 0 {
		return
	}

	m.ResetColumnWidths()

	if distance := m.previousColumnDistanceAway(); distance > 0 {
		m.viewport.MoveLeft(distance)
	}

	m.UpdateViewport()
}

func (m *Model) MoveColRight(n int) {
	if m.cursor.colIdx >= len(m.cols)-1 {
		return
	}

	m.ResetColumnWidths()
	m.cursor.colIdx = clamp(m.cursor.colIdx+n, 0, len(m.cols)-1)

	if distance := m.nextColumnDistanceAway(); distance > 0 {
		m.viewport.MoveRight(distance)
	}

	m.UpdateViewport()
}

func (m *Model) previousColumnDistanceAway() int {
	colsToTheRight := m.cols[m.cursor.colIdx:]
	horizontalPadding := m.styles.Cell.GetHorizontalPadding()
	widthOfColsToRight := 0

	for _, col := range colsToTheRight {
		widthOfColsToRight += col.Width + horizontalPadding
	}

	remainingRightSpace := m.contentWidth - m.viewport.XOffset

	if widthOfColsToRight > remainingRightSpace {
		return widthOfColsToRight - remainingRightSpace
	}

	return 0
}

func (m *Model) nextColumnDistanceAway() int {
	// NOTE: I figured out why I'm having issues
	// This logic doesn't work when the column isn't expanded
	// Need to beef this up to support that I think
	colsUpToNow := m.cols[:m.cursor.colIdx+1]
	widthOfCols := 0
	horizontalPadding := m.styles.Cell.GetHorizontalPadding()

	for _, col := range colsUpToNow {
		widthOfCols += col.Width + horizontalPadding
	}

	currentViewportX := m.Width() + m.viewport.XOffset

	if currentViewportX < widthOfCols {
		return widthOfCols - currentViewportX
	}

	return 0
}

// GotoTop moves the selection to the first row.
func (m *Model) GotoTop() {
	m.MoveRowUp(m.cursor.rowIdx)
	m.AdjustColumnWidth()
}

// GotoBottom moves the selection to the last row.
func (m *Model) GotoBottom() {
	m.MoveRowDown(len(m.rows))
	m.AdjustColumnWidth()
}

func (m Model) headersView() string {
	s := make([]string, 0, len(m.cols))
	for _, col := range m.cols {
		if col.Width <= 0 {
			continue
		}
		style := lipgloss.NewStyle().Width(col.Width).MaxWidth(col.Width).Inline(true)
		renderedCell := style.Render(runewidth.Truncate(col.Title, col.Width, "…"))
		s = append(s, m.styles.Header.Render(renderedCell))
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, s...)
}

func (m *Model) renderRow(r int) string {
	s := make([]string, 0, len(m.cols))
	for i, cell := range m.rows[r] {
		if m.cols[i].Width <= 0 {
			continue
		}
		style := lipgloss.NewStyle().Width(m.cols[i].Width).MaxWidth(m.cols[i].Width).Inline(true)

		// NOTE: This is where we render the cell styles. This is probably fine for most unselected cells?
		var renderedCell string

		// This is where we style the highlighted cell
		if r == m.cursor.rowIdx && i == m.cursor.colIdx {
			renderedCell = m.styles.Selected.Render(m.styles.Cell.Render(style.Render(runewidth.Truncate(cell.Value, m.cols[i].Width, "…"))))
		} else {
			renderedCell = m.styles.Cell.Render(style.Render(runewidth.Truncate(cell.Value, m.cols[i].Width, "…")))
		}

		s = append(s, renderedCell)
	}

	row := lipgloss.JoinHorizontal(lipgloss.Top, s...)

	return row
}

func (m *Model) widthOfCols() int {
	widthOfCols := 0
	horizontalPadding := m.styles.Cell.GetHorizontalPadding()

	for _, col := range m.cols {
		widthOfCols += col.Width + horizontalPadding
	}

	return widthOfCols
}

func max(a, b int) int {
	if a > b {
		return a
	}

	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}

	return b
}

func clamp(v, low, high int) int {
	return min(max(v, low), high)
}
