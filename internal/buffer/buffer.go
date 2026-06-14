package buffer

import (
	"strings"
)

// LineCol represents a position in the buffer.
type LineCol struct {
	Line int
	Col  int
}

// Buffer represents the in-memory text document.
// It handles line storage, cursor movement, insertion/deletion,
// selection management, and integrates with the History system for undo/redo.
type Buffer struct {
	lines          []string
	cursorLine     int
	cursorCol      int
	selectionStart *LineCol
	selectionEnd   *LineCol
	isSelecting    bool
	history        *History
	filename       string // Optional: tracks the current file being edited
}

// New creates a new empty Buffer with an undo history limited to maxEntries.
func New(maxEntries int) *Buffer {
	return &Buffer{
		lines:     []string{""},
		cursorLine: 0,
		cursorCol:  0,
		history:   NewHistory(maxEntries),
	}
}

// Filename returns the current buffer filename.
func (b *Buffer) Filename() string {
	return b.filename
}

// SetFilename sets the current buffer filename.
func (b *Buffer) SetFilename(name string) {
	b.filename = name
}

// Lines returns a copy of the current lines. Safe to use externally.
func (b *Buffer) Lines() []string {
	cpy := make([]string, len(b.lines))
	copy(cpy, b.lines)
	return cpy
}

// SetLines replaces all lines with new content. Useful for loading files.
func (b *Buffer) SetLines(newLines []string) {
	b.history.PushSnapshot(b.lines, b.cursorLine, b.cursorCol)
	b.lines = newLines
	b.cursorLine = 0
	b.cursorCol = 0
	b.selectionStart = nil
	b.selectionEnd = nil
	b.isSelecting = false
}

// CursorPosition returns the current cursor coordinates.
func (b *Buffer) CursorPosition() LineCol {
	return LineCol{b.cursorLine, b.cursorCol}
}

// SetCursorPosition sets the cursor coordinates.
// Panics if line index is out of bounds. Column clamping is handled internally.
func (b *Buffer) SetCursorPosition(line, col int) {
	if line < 0 {
		line = 0
	}
	if line >= len(b.lines) {
		line = len(b.lines) - 1
	}
	col = clamp(col, 0, len(b.lines[line]))
	b.cursorLine = line
	b.cursorCol = col
}

// MoveCursorUp moves cursor up one line, preserving column position.
func (b *Buffer) MoveCursorUp() {
	if b.cursorLine > 0 {
		b.cursorLine--
		b.cursorCol = clamp(b.cursorCol, 0, len(b.lines[b.cursorLine]))
	}
}

// MoveCursorDown moves cursor down one line, preserving column position.
func (b *Buffer) MoveCursorDown() {
	if b.cursorLine < len(b.lines)-1 {
		b.cursorLine++
		b.cursorCol = clamp(b.cursorCol, 0, len(b.lines[b.cursorLine]))
	}
}

// MoveCursorLeft moves cursor left one character, handling line wrapping.
func (b *Buffer) MoveCursorLeft() {
	if b.cursorCol > 0 {
		b.cursorCol--
	} else if b.cursorLine > 0 {
		b.cursorLine--
		b.cursorCol = len(b.lines[b.cursorLine])
	}
}

// MoveCursorRight moves cursor right one character, handling line wrapping.
func (b *Buffer) MoveCursorRight() {
	if b.cursorCol < len(b.lines[b.cursorLine]) {
		b.cursorCol++
	} else if b.cursorLine < len(b.lines)-1 {
		b.cursorLine++
		b.cursorCol = 0
	}
}

// MoveCursorHome moves cursor to the beginning of the current line.
func (b *Buffer) MoveCursorHome() {
	b.cursorCol = 0
}

// MoveCursorEnd moves cursor to the end of the current line.
func (b *Buffer) MoveCursorEnd() {
	b.cursorCol = len(b.lines[b.cursorLine])
}

// InsertChar inserts a single character at the cursor position.
// Handles line splitting when inserting into the middle of a line.
func (b *Buffer) InsertChar(char byte) {
	b.clearSelection()

	line := b.lines[b.cursorLine]
	before := line[:b.cursorCol]
	after := line[b.cursorCol:]

	b.lines[b.cursorLine] = before + string(char) + after
	b.cursorCol++
	b.history.PushSnapshot(b.lines, b.cursorLine, b.cursorCol)
}

// InsertLine inserts a newline, splitting the current line into two.
func (b *Buffer) InsertLine() {
	b.clearSelection()

	currentLine := b.lines[b.cursorLine]
	b.lines[b.cursorLine] = currentLine[:b.cursorCol]
	b.lines = append(b.lines, "")
	// Insert the remainder into the new line
	remainder := currentLine[b.cursorCol:]
	b.lines[b.cursorLine+1] = remainder

	b.cursorLine++
	b.cursorCol = 0
	b.history.PushSnapshot(b.lines, b.cursorLine, b.cursorCol)
}

// DeleteLeft deletes the character to the left of the cursor (Backspace).
func (b *Buffer) DeleteLeft() {
	if b.cursorCol == 0 && b.cursorLine == 0 {
		return // Nothing to delete
	}

	oldCol := b.cursorCol
	b.clearSelection()

	if b.cursorCol > 0 {
		// Delete within the same line
		line := b.lines[b.cursorLine]
		b.lines[b.cursorLine] = line[:b.cursorCol-1] + line[b.cursorCol:]
		b.cursorCol--
	} else {
		// Merge with previous line
		b.cursorLine--
		oldCol = len(b.lines[b.cursorLine])
		b.lines[b.cursorLine] = b.lines[b.cursorLine] + b.lines[b.cursorLine+1]
		b.lines = append(b.lines[:b.cursorLine+1], b.lines[b.cursorLine+2:]...)
		b.cursorCol = oldCol
	}
	b.history.PushSnapshot(b.lines, b.cursorLine, b.cursorCol)
}

// DeleteRight deletes the character to the right of the cursor (Delete key).
func (b *Buffer) DeleteRight() {
	if b.cursorLine >= len(b.lines) || b.cursorCol == len(b.lines[b.cursorLine]) {
		return // Nothing to delete
	}

	b.clearSelection()

	line := b.lines[b.cursorLine]
	b.lines[b.cursorLine] = line[:b.cursorCol] + line[b.cursorCol+1:]
	b.history.PushSnapshot(b.lines, b.cursorLine, b.cursorCol)
}

// DeleteSelection removes the currently selected text.
func (b *Buffer) DeleteSelection() {
	if !b.isSelecting || b.selectionStart == nil || b.selectionEnd == nil {
		return
	}

	start := b.selectionStart
	end := b.selectionEnd

	// Normalize so start is always before end
	if start.Line > end.Line || (start.Line == end.Line && start.Col > end.Col) {
		start, end = end, start
	}

	// Delete the selected range
	if start.Line == end.Line {
		// Single line selection
		line := b.lines[start.Line]
		b.lines[start.Line] = line[:start.Col] + line[end.Col:]
		b.cursorLine = start.Line
		b.cursorCol = start.Col
	} else {
		// Multi-line selection: merge lines and delete everything in between
		keep := b.lines[start.Line][:start.Col] + b.lines[end.Line][end.Col:]
		b.lines = append(b.lines[:start.Line], keep)
		b.lines = append(b.lines, b.lines[end.Line+1:]...)
		b.cursorLine = start.Line
		b.cursorCol = start.Col
	}

	b.clearSelection()
	b.history.PushSnapshot(b.lines, b.cursorLine, b.cursorCol)
}

// SelectedText returns the text currently selected.
func (b *Buffer) SelectedText() string {
	if !b.isSelecting || b.selectionStart == nil || b.selectionEnd == nil {
		return ""
	}

	start := b.selectionStart
	end := b.selectionEnd

	if start.Line > end.Line || (start.Line == end.Line && start.Col > end.Col) {
		start, end = end, start
	}

	var parts []string
	for i := start.Line; i <= end.Line; i++ {
		if i == start.Line {
			parts = append(parts, b.lines[i][start.Col:])
		} else if i == end.Line {
			parts = append(parts, b.lines[i][:end.Col])
		} else {
			parts = append(parts, b.lines[i])
		}
	}
	return strings.Join(parts, "\n")
}

// StartSelection marks the current cursor position as the selection start.
func (b *Buffer) StartSelection() {
	if b.selectionStart == nil {
		b.selectionStart = &LineCol{b.cursorLine, b.cursorCol}
	}
	b.isSelecting = true
}

// UpdateSelection sets the current cursor position as the selection end.
func (b *Buffer) UpdateSelection() {
	b.selectionEnd = &LineCol{b.cursorLine, b.cursorCol}
}

// ClearSelection clears any active selection.
func (b *Buffer) ClearSelection() {
	b.clearSelection()
}

// HasSelection returns true if text is currently selected.
func (b *Buffer) HasSelection() bool {
	return b.isSelecting && b.selectionStart != nil && b.selectionEnd != nil
}

// Undo rolls back the last change.
func (b *Buffer) Undo() bool {
	if !b.history.CanUndo() {
		return false
	}
	prevLines, prevLine, prevCol := b.history.Undo()
	b.lines = prevLines
	b.cursorLine = prevLine
	b.cursorCol = prevCol
	b.clearSelection()
	return true
}

// Redo re-applies an undone change.
func (b *Buffer) Redo() bool {
	if !b.history.CanRedo() {
		return false
	}
	nextLines, nextLine, nextCol := b.history.Redo()
	b.lines = nextLines
	b.cursorLine = nextLine
	b.cursorCol = nextCol
	b.clearSelection()
	return true
}

// IsModified checks if the buffer has unsaved changes compared to its last saved state.
// Note: For MVP, we'll consider any change as modified until explicitly saved.
// A full implementation would hash the content or track dirty state.
func (b *Buffer) IsModified() bool {
	return b.history.ModifiedCount() > 0
}

// ResetModified resets the dirty counter after a successful save.
func (b *Buffer) ResetModified() {
	b.history.ResetModified()
}

// clearSelection is an internal helper to reset selection state.
func (b *Buffer) clearSelection() {
	b.selectionStart = nil
	b.selectionEnd = nil
	b.isSelecting = false
}

// clamp ensures a value stays within [min, max].
func clamp(val, min, max int) int {
	if val < min {
		return min
	}
	if val > max {
		return max
	}
	return val
}
