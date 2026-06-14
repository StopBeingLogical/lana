# Phase 1: The Buffer Engine

## Overview

Phase 1 builds the core text manipulation engine for Lana. This module is completely decoupled from the UI—it doesn't know about terminal colors, keypresses, or `bubbletea`. It only knows about lines, characters, cursor positions, and history management.

## Module Structure

| File | Purpose |
|---|---|
| `internal/buffer/buffer.go` | Core `Buffer` struct, cursor movement, insert/delete, selection, and undo/redo integration |
| `internal/buffer/history.go` | Bounded undo/redo stack with snapshot storage and forward/backward traversal |

## Key Design Decisions

### 1. Text Representation: `[]string` (Slice of Lines)
We store text as a slice of strings, where each string represents one line.

**Why this approach?**
- **Simplicity**: A slice of strings is the most intuitive representation for beginners. Each index maps directly to a line number.
- **Sufficient for MVP**: For plain-text files under ~100KB, `[]string` performs well. The `O(n)` operations (insertion/deletion in the middle of a line) are acceptable for educational purposes.
- **Alternative considered**: A "Gap Buffer" or "Rope" data structure offers `O(1)` edits near the cursor, but adds significant complexity that obscures the core editor logic for a textbook project.

**Gotcha for Go beginners**: Slices are reference types. When we return `lines` from the buffer, we return a *copy* (`append([]string(nil), lines...)`) to prevent external code from accidentally mutating internal state. This is called defensive copying.

### 2. Snapshot-Based Undo/Redo
Instead of storing individual edit operations (e.g., "insert 'a' at line 2"), we store full snapshots of the buffer state (lines + cursor position).

**Why snapshots?**
- **Reliability**: Operations can interact in unpredictable ways (e.g., delete then insert). Storing operations requires complex merge/conflict logic. Snapshots are bulletproof.
- **Simplicity**: Copying a `[]string` slice is straightforward. Implementing an operation stack requires tracking line boundaries, column offsets, and handling edge cases like merges.
- **Trade-off**: Snapshots use more memory. We mitigate this with a hard limit of 500 entries and by only storing what's necessary.

**Gotcha for Go beginners**: The `pos` pointer in the history stack enables true forward/backward traversal. Many beginners try to use two separate stacks (undo/redo), which makes "redo then edit" logic messy. A single array with an index pointer is the idiomatic Go pattern for this.

### 3. Selection State
Selection is tracked using two `LineCol` pointers (`selectionStart`, `selectionEnd`). The `isSelecting` boolean distinguishes between "dragging to select" and "cursor moved after selection started."

**Why pointers?** `nil` elegantly represents "no selection" without requiring sentinel values or extra flags.

**Gotcha for Go beginners**: When normalizing selection (ensuring start is before end), we swap pointers rather than swapping values. This is safe because we're swapping the *pointers themselves*, not the memory they point to.

### 4. Cursor Boundaries & Clamping
Cursor movement wraps between lines and clamps column positions to valid ranges. The `clamp()` helper ensures we never panic with index-out-of-bounds errors.

**Gotcha for Go beginners**: In Go, accessing `slice[i]` where `i >= len(slice)` causes a panic. Always validate bounds before access, or use defensive checks like `clamp()` to guarantee safe indices.

## API Surface

| Method | Description |
|---|---|
| `New(maxEntries int)` | Creates a buffer with undo history |
| `Lines() []string` | Returns a copy of current lines |
| `SetLines([]string)` | Replaces all lines (for file loading) |
| `CursorPosition() LineCol` | Returns current cursor coordinates |
| `SetCursorPosition(line, col int)` | Moves cursor (with bounds clamping) |
| `MoveCursorUp/Down/Left/Right` | Standard navigation with line wrapping |
| `MoveCursorHome/End` | Line-bound navigation |
| `InsertChar(byte)` | Inserts a character, splits line if needed |
| `InsertLine()` | Inserts newline, splits current line |
| `DeleteLeft/Right` | Backspace and Delete key behavior |
| `DeleteSelection()` | Removes highlighted text |
| `SelectedText() string` | Returns currently selected content |
| `StartSelection()` / `UpdateSelection()` / `ClearSelection()` | Selection lifecycle |
| `Undo()` / `Redo()` | Revert/restore changes |

## Next Steps

Phase 2 will implement:
- `internal/filesystem/` — File I/O abstraction (read/write/list current directory)
- `internal/theme/` — Tokyo Night color palette for `lipgloss` integration

These modules will be designed with interface-based decoupling so the UI layer can swap implementations later (e.g., for future cloud saves or different themes).
