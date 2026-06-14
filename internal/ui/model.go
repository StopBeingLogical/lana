package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"lana/internal/buffer"
	"lana/internal/filesystem"
	"lana/internal/theme"
)

// ViewMode represents the current state of the editor.
type ViewMode int

const (
	ModeNormal   ViewMode = iota // Default editing mode
	ModeSearch                    // User is typing a search query
	ModeReplace                   // User is typing a replace query
	ModeFilePicker                // User is selecting a file to open
	ModeSave                      // User is entering a filename to save
	ModeSearchResult              // Showing search results overlay
)

// Model holds the complete application state.
type Model struct {
	buf      *buffer.Buffer
	fs       filesystem.Filesystem
	viewMode ViewMode

	// UI state
	searchQuery   string
	replaceQuery  string
	fileList      []string // For file picker
	cursorIdx     int      // For file picker navigation
	statusMsg     string   // Temporary status bar messages
	statusTime    int      // Frames to display status
	isError       bool     // Status message color (red vs green)
	searchResults []buffer.LineCol
	currentMatch  int      // Current match index
	totalMatches  int      // Total matches found

	// Terminal dimensions
	width  int
	height int
}

// NewModel creates a new editor model.
func NewModel(fs filesystem.Filesystem, initFile string) *Model {
	m := &Model{
		buf:      buffer.New(500),
		fs:       fs,
		viewMode: ModeNormal,
		statusMsg: "Ready",
	}

	// If an initial file was passed via CLI, try to load it
	if initFile != "" {
		absPath, _ := fs.Abs(initFile)
		if data, err := fs.ReadFile(absPath); err == nil {
			lines := splitLines(data)
			m.buf.SetLines(lines)
			m.buf.SetFilename(absPath)
		} else {
			m.setStatus(fmt.Sprintf("Error opening %s: %v", initFile, err), true)
		}
	}

	// List files in current directory for the picker
	list, err := fs.ListDir(".")
	if err == nil {
		m.fileList = list
	}

	return m
}

// Init satisfies the bubbletea.Model interface.
func (m *Model) Init() tea.Cmd {
	return nil
}

// Update handles all input and state transitions.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		switch m.viewMode {
		case ModeNormal:
			return m.updateNormal(msg)
		case ModeSearch:
			return m.updateSearch(msg)
		case ModeReplace:
			return m.updateReplace(msg)
		case ModeFilePicker:
			return m.updateFilePicker(msg)
		case ModeSave:
			return m.updateSave(msg)
		case ModeSearchResult:
			return m.updateSearchResult(msg)
		}
	}
	return m, nil
}

// updateNormal handles input in normal editing mode.
func (m *Model) updateNormal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	// Navigation
	case "up":
		m.buf.MoveCursorUp()
		m.buf.ClearSelection()
	case "down":
		m.buf.MoveCursorDown()
		m.buf.ClearSelection()
	case "left":
		m.buf.MoveCursorLeft()
		m.buf.ClearSelection()
	case "right":
		m.buf.MoveCursorRight()
		m.buf.ClearSelection()
	case "home":
		m.buf.MoveCursorHome()
		m.buf.ClearSelection()
	case "end":
		m.buf.MoveCursorEnd()
		m.buf.ClearSelection()

	// Selection
	case "shift+left", "shift+right", "shift+up", "shift+down":
		if !m.buf.HasSelection() {
			m.buf.StartSelection()
		}
		m.buf.UpdateSelection()

	// Editing
	case "backspace":
		m.buf.DeleteLeft()
	case "delete":
		m.buf.DeleteRight()
	case "enter":
		m.buf.InsertLine()

	// Commands
	case "ctrl+z":
		if m.buf.Undo() {
			m.setStatus("Undone", false)
		} else {
			m.setStatus("Nothing to undo", true)
		}
	case "ctrl+y":
		if m.buf.Redo() {
			m.setStatus("Redone", false)
		} else {
			m.setStatus("Nothing to redo", true)
		}
	case "ctrl+s":
		return m.saveFile()
	case "ctrl+q":
		return m, tea.Quit
	case "ctrl+f":
		m.viewMode = ModeSearch
		m.searchQuery = ""
		return m, nil
	case "ctrl+h":
		m.viewMode = ModeReplace
		m.searchQuery = ""
		m.replaceQuery = ""
		return m, nil
	case "ctrl+o":
		m.viewMode = ModeFilePicker
		m.cursorIdx = 0
		return m, nil

	default:
		// Insert printable characters
		if len(msg.String()) == 1 {
			r := []rune(msg.String())[0]
			if r >= 32 && r <= 126 { // Basic printable ASCII
				m.buf.InsertChar(byte(r))
			}
		}
	}
	return m, nil
}

// updateSearch handles input while searching.
func (m *Model) updateSearch(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		if m.searchQuery == "" {
			m.setStatus("No search query", true)
			return m, nil
		}
		result := m.buf.ForwardSearch(m.searchQuery)
		if result.Found {
			m.buf.SetCursorPosition(result.Line, result.Col)
			m.setStatus(fmt.Sprintf("Found 1 match at line %d, col %d", result.Line+1, result.Col+1), false)
		} else {
			m.setStatus(fmt.Sprintf("Not found: %s", m.searchQuery), true)
		}
		m.viewMode = ModeNormal
		return m, nil
	case "esc", "ctrl+c":
		m.viewMode = ModeNormal
		return m, nil
	case "backspace":
		if len(m.searchQuery) > 0 {
			runes := []rune(m.searchQuery)
			m.searchQuery = string(runes[:len(runes)-1])
		}
	case "shift+up", "shift+down", "shift+left", "shift+right":
		// Ignore shift keys in search mode
		return m, nil
	default:
		if len(msg.String()) == 1 {
			r := []rune(msg.String())[0]
			if r >= 32 && r <= 126 { // Basic printable ASCII
				m.searchQuery += msg.String()
			}
		}
	}
	return m, nil
}

// updateReplace handles input in replace mode.
func (m *Model) updateReplace(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		if m.searchQuery == "" {
			m.setStatus("No search query", true)
			return m, nil
		}
		if m.replaceQuery == "" {
			m.setStatus("No replace query", true)
			return m, nil
		}
		result, _ := m.buf.ReplaceFirst(m.searchQuery, m.replaceQuery)
		if result {
			m.setStatus(fmt.Sprintf("Replaced: %s → %s", m.searchQuery, m.replaceQuery), false)
		} else {
			m.setStatus(fmt.Sprintf("Not found: %s", m.searchQuery), true)
		}
		m.viewMode = ModeNormal
		return m, nil
	case "esc", "ctrl+c":
		m.viewMode = ModeNormal
		return m, nil
	case "ctrl+d":
		// Delete current match and move to next
		if m.searchQuery != "" {
			count := m.buf.ReplaceAll(m.searchQuery, m.replaceQuery)
			m.setStatus(fmt.Sprintf("Replaced %d occurrences", count), false)
		}
		m.viewMode = ModeNormal
		return m, nil
	case "backspace":
		if len(m.searchQuery) > 0 {
			runes := []rune(m.searchQuery)
			m.searchQuery = string(runes[:len(runes)-1])
		}
	default:
		if len(m.replaceQuery) == 0 && len(msg.String()) == 1 {
			r := []rune(msg.String())[0]
			if r >= 32 && r <= 126 { // Basic printable ASCII
				m.searchQuery += msg.String()
			}
		} else if len(m.replaceQuery) >= 0 && len(msg.String()) == 1 {
			r := []rune(msg.String())[0]
			if r >= 32 && r <= 126 { // Basic printable ASCII
				m.replaceQuery += msg.String()
			}
		}
	}
	return m, nil
}

// updateSearchResult handles input when showing search results.
func (m *Model) updateSearchResult(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter", "up", "down", "left", "right":
		if m.currentMatch >= 0 && m.currentMatch < len(m.searchResults) {
			pos := m.searchResults[m.currentMatch]
			m.buf.SetCursorPosition(pos.Line, pos.Col)
		}
		m.viewMode = ModeNormal
		return m, nil
	case "esc", "ctrl+c":
		m.viewMode = ModeNormal
		return m, nil
	default:
		if len(msg.String()) == 1 {
			r := []rune(msg.String())[0]
			if r >= 32 && r <= 126 { // Basic printable ASCII
				m.searchQuery += msg.String()
			}
		}
	}
	return m, nil
}

// updateFilePicker handles input in the file selection view.
func (m *Model) updateFilePicker(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up":
		if m.cursorIdx > 0 {
			m.cursorIdx--
		}
	case "down":
		if m.cursorIdx < len(m.fileList)-1 {
			m.cursorIdx++
		}
	case "enter":
		if m.cursorIdx >= 0 && m.cursorIdx < len(m.fileList) {
			filename := m.fileList[m.cursorIdx]
			absPath, _ := m.fs.Abs(filename)
			if data, err := m.fs.ReadFile(absPath); err == nil {
				lines := splitLines(data)
				m.buf.SetLines(lines)
				m.buf.SetFilename(absPath)
				m.setStatus(fmt.Sprintf("Opened: %s", filename), false)
			} else {
				m.setStatus(fmt.Sprintf("Error: %v", err), true)
			}
		}
		m.viewMode = ModeNormal
		return m, nil
	case "esc":
		m.viewMode = ModeNormal
		return m, nil
	}
	return m, nil
}

// updateSave handles input when saving.
func (m *Model) updateSave(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		if m.searchQuery == "" {
			m.setStatus("No filename provided", true)
			m.viewMode = ModeNormal
			return m, nil
		}
		m.buf.SetFilename(m.searchQuery)
		m.viewMode = ModeNormal
		return m.saveFile()
	case "esc":
		m.viewMode = ModeNormal
		return m, nil
	case "backspace":
		if len(m.searchQuery) > 0 {
			runes := []rune(m.searchQuery)
			m.searchQuery = string(runes[:len(runes)-1])
		}
	default:
		if len(msg.String()) == 1 {
			r := []rune(msg.String())[0]
			if r >= 32 && r <= 126 { // Basic printable ASCII
				m.searchQuery += msg.String()
			}
		}
	}
	return m, nil
}

// saveFile handles the actual file writing operation.
func (m *Model) saveFile() (tea.Model, tea.Cmd) {
	filename := m.buf.Filename()
	if filename == "" {
		m.setStatus("No filename set. Use Ctrl+O to pick one first.", true)
		return m, nil
	}

	// Convert buffer lines back to bytes
	var content []byte
	lines := m.buf.Lines()
	for i, line := range lines {
		if i > 0 {
			content = append(content, '\n')
		}
		content = append(content, []byte(line)...)
	}

	if err := m.fs.WriteFile(filename, content); err != nil {
		m.setStatus(fmt.Sprintf("Save failed: %v", err), true)
		return m, nil
	}

	m.buf.ResetModified()
	m.setStatus("Saved successfully", false)
	return m, nil
}

// View renders the application UI.
func (m *Model) View() string {
	switch m.viewMode {
	case ModeFilePicker:
		return m.renderFilePicker()
	case ModeSearch:
		return m.renderSearch()
	case ModeReplace:
		return m.renderReplace()
	default:
		return m.renderEditor()
	}
}

// renderEditor draws the main text editor view.
func (m *Model) renderEditor() string {
	lines := m.buf.Lines()
	cursor := m.buf.CursorPosition()

	var editorLines []string
	for i, line := range lines {
		if i >= m.height-3 { // Reserve space for status bar
			break
		}
		editorLines = append(editorLines, line)
	}

	// Highlight cursor line
	var rendered string
	for i, line := range editorLines {
		if i == cursor.Line {
			rendered += theme.SelectionStyle.Render(line) + "\n"
		} else {
			rendered += theme.LineStyle.Render(line) + "\n"
		}
	}

	// Status bar
	statusBar := m.renderStatusBar()
	return lipgloss.JoinVertical(lipgloss.Left, rendered, statusBar)
}

// renderFilePicker draws the file selection dialog.
func (m *Model) renderFilePicker() string {
	var content string
	content += theme.TitleStyle.Render("Select a file to open:") + "\n\n"

	for i, file := range m.fileList {
		if i == m.cursorIdx {
			content += theme.Prompt.Render(" > ") + theme.FileItem.Render(file) + "\n"
		} else {
			content += theme.FgDarkStyle.Render("   ") + theme.FileItem.Render(file) + "\n"
		}
	}

	content += "\n" + theme.HelpStyle.Render("↑/↓: navigate  enter: open  esc: cancel")
	return lipgloss.NewStyle().Width(m.width).Render(content)
}

// renderSearch draws the search prompt.
func (m *Model) renderSearch() string {
	content := theme.SearchPrompt.Render("Search: ") + theme.SearchQuery.Render(m.searchQuery) + "_"
	return lipgloss.NewStyle().Width(m.width).Align(lipgloss.Right).Render(content)
}

// renderReplace draws the replace prompt.
func (m *Model) renderReplace() string {
	content := theme.SearchPrompt.Render("Search: ") + theme.SearchQuery.Render(m.searchQuery)
	content += "\n" + theme.SearchPrompt.Render("Replace: ") + theme.SearchQuery.Render(m.replaceQuery) + "_"
	return lipgloss.NewStyle().Width(m.width).Align(lipgloss.Right).Render(content)
}

// renderStatusBar draws the bottom status bar.
func (m *Model) renderStatusBar() string {
	cursor := m.buf.CursorPosition()
	filename := m.buf.Filename()
	if filename == "" {
		filename = "unnamed"
	}

	statusText := fmt.Sprintf(" %s | Line %d, Col %d | Lana v0.1.0 ",
		filename, cursor.Line+1, cursor.Col+1)

	if m.statusMsg != "" {
		if m.isError {
			statusText += "| " + theme.StatusError.Render(m.statusMsg)
		} else {
			statusText += "| " + theme.StatusSuccess.Render(m.statusMsg)
		}
	}

	return theme.StatusStyle.Render(statusText)
}

// setStatus sets a temporary status bar message.
func (m *Model) setStatus(msg string, isError bool) {
	m.statusMsg = msg
	m.isError = isError
	m.statusTime = 3 // Display for 3 frames
}

// splitLines converts raw bytes into a slice of strings.
func splitLines(data []byte) []string {
	raw := string(data)
	if raw == "" {
		return []string{""}
	}
	return strings.SplitAfter(raw, "\n")
}
