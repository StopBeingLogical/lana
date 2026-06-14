package buffer

// Snapshot represents a saved state of the buffer lines and cursor position.
type Snapshot struct {
	lines      []string
	cursorLine int
	cursorCol  int
}

// History manages undo/redo operations using a bounded stack of snapshots.
// It uses a simple array-based stack with a pointer to track the current position.
// This allows forward and backward traversal without reallocating.
type History struct {
	stack      []Snapshot
	pos        int
	maxEntries int
	// modifiedCount tracks how many operations have been performed
	// since the last "save" point. Used for UI "unsaved changes" indicators.
	dirtyCount int
}

// NewHistory creates a new History manager with a maximum stack size.
func NewHistory(maxEntries int) *History {
	return &History{
		stack:      make([]Snapshot, 0, maxEntries),
		pos:        -1, // No history yet
		maxEntries: maxEntries,
	}
}

// PushSnapshot saves the current buffer state to the undo stack.
// If we're in the middle of the history (after an undo), it truncates the forward stack.
// If the stack is full, it drops the oldest entry.
func (h *History) PushSnapshot(lines []string, cursorLine, cursorCol int) {
	newSnap := Snapshot{
		lines:      append([]string(nil), lines...), // Deep copy
		cursorLine: cursorLine,
		cursorCol:  cursorCol,
	}

	// If we're not at the end, remove future states (standard editor behavior)
	if h.pos < len(h.stack)-1 {
		h.stack = h.stack[:h.pos+1]
	}

	// If stack is full, drop the oldest
	if len(h.stack) == h.maxEntries {
		h.stack = h.stack[1:]
	} else {
		h.pos++
	}

	// Append new state
	if h.pos < len(h.stack) {
		h.stack[h.pos] = newSnap
	} else {
		h.stack = append(h.stack, newSnap)
	}

	h.dirtyCount++
}

// CanUndo returns true if there are previous states to revert to.
func (h *History) CanUndo() bool {
	return h.pos > 0
}

// Undo retrieves the previous state and moves the pointer back.
func (h *History) Undo() ([]string, int, int) {
	if !h.CanUndo() {
		return nil, 0, 0
	}
	h.pos--
	return h.peek()
}

// CanRedo returns true if there are undone states to re-apply.
func (h *History) CanRedo() bool {
	return h.pos < len(h.stack)-1
}

// Redo retrieves the next state and moves the pointer forward.
func (h *History) Redo() ([]string, int, int) {
	if !h.CanRedo() {
		return nil, 0, 0
	}
	h.pos++
	return h.peek()
}

// peek returns the snapshot at the current pointer position.
func (h *History) peek() (lines []string, cursorLine, cursorCol int) {
	snap := h.stack[h.pos]
	return snap.lines, snap.cursorLine, snap.cursorCol
}

// ModifiedCount returns the number of changes since the last save point.
func (h *History) ModifiedCount() int {
	return h.dirtyCount
}

// ResetModified resets the modified counter (e.g., after a successful save).
func (h *History) ResetModified() {
	h.dirtyCount = 0
}
