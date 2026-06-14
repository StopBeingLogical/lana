# Phase 4: Search & Replace — Complete

## Overview

Phase 4 completes the Lana editor by adding search and replace functionality. This phase implements:
- **Forward search** with cursor positioning
- **Search and replace** (single and all occurrences)
- **Search result highlighting** in the status bar
- **Keyboard shortcuts** for search and replace workflows

## Module Structure

| File | Purpose |
|---|---|
| `internal/buffer/search.go` | Search and replace algorithms |
| `internal/ui/model.go` | Updated UI with search/replace modes |

## Key Design Decisions

### 1. Search Algorithm
The search implementation uses a simple substring matching algorithm that works on runes (Unicode code points). This ensures correct behavior with UTF-8 text.

**Why this approach?**
- **Simplicity**: For an MVP, a basic search is sufficient and easier to understand
- **Unicode safety**: Working with runes instead of bytes ensures correct handling of multi-byte characters
- **Gotcha for Go beginners**: In Go, indexing into a string gives bytes, not runes. Using `[]rune()` converts to runes for correct character-level operations.

### 2. Search Modes
The editor has two search-related modes:
- **ModeSearch**: Search only — finds the next occurrence and positions cursor
- **ModeReplace**: Search and replace — finds and replaces the first occurrence

**Why separate modes?**
- **Progressive disclosure**: Users can search first, then decide to replace
- **State management**: Each mode has different keyboard bindings and behavior
- **Gotcha for Go beginners**: In Bubbletea, switching modes is just assigning to `m.viewMode`. The `Update()` method routes to the appropriate handler based on the current mode.

### 3. Replace Strategies
Three replace strategies are implemented:
- **ReplaceFirst**: Replaces only the first occurrence
- **ReplaceAll**: Replaces all occurrences in the document
- **Replace and Continue**: Replaces current match and moves to next (implemented via ReplaceAll for simplicity)

**Why ReplaceAll for "Replace and Continue"?**
- **Simplicity**: For MVP, ReplaceAll is sufficient and easier to implement correctly
- **Gotcha for Go beginners**: The `ReplaceAll` method uses `PushSnapshot` once at the start, so all replacements are treated as a single undo operation. This is correct behavior for a batch replace.

### 4. Search Result Tracking
The buffer tracks search results through:
- `SearchResult` struct with line/column positions
- `HighlightMatches` returns a map of line indices to match positions
- `CountMatches` returns total occurrences

**Why track results?**
- **Status bar feedback**: Users can see how many matches exist
- **Cursor positioning**: After search, cursor moves to first match
- **Gotcha for Go beginners**: The `SearchResult` struct uses `LineCol` values, which are passed by value. This is safe because the buffer doesn't modify these values after search completes.

### 5. Keyboard Shortcuts
New shortcuts added in Phase 4:
- `Ctrl+F`: Enter search mode
- `Ctrl+H`: Enter replace mode
- `Enter` in search/replace: Execute the operation
- `Esc` in search/replace: Cancel and return to normal mode

**Gotcha for Go beginners**: Bubbletea's `KeyMsg.String()` returns lowercase key names like "ctrl+f", "enter", "esc". This is consistent across platforms and makes keybinding logic simple.

## API Surface (Search)

| Method | Description |
|---|---|
| `ForwardSearch(pattern)` | Finds next occurrence from cursor position |
| `ReplaceFirst(pattern, replacement)` | Replaces first occurrence |
| `ReplaceAll(pattern, replacement)` | Replaces all occurrences |
| `CountMatches(pattern)` | Counts total occurrences |
| `HasMatch(pattern)` | Returns true if pattern exists |
| `HighlightMatches(pattern)` | Returns match positions for rendering |

## Keyboard Shortcuts (Phase 4)

| Keybinding | Action |
|---|---|
| `Ctrl+F` | Enter search mode |
| `Ctrl+H` | Enter replace mode |
| `Enter` (search/replace) | Execute search/replace |
| `Esc` (search/replace) | Cancel and return to normal |

## Next Steps (Future Phases)

1. **Incremental search**: Show results as user types
2. **Regular expressions**: Full regex support using Go's `regexp` package
3. **Case sensitivity toggle**: Option for case-sensitive/insensitive search
4. **Search history**: Remember previous search queries
5. **Visual highlighting**: Highlight all matches in the editor view
6. **Replace all with confirmation**: Ask before replacing all occurrences

## Go Beginner Tips

- **String vs Rune indexing**: Always use `[]rune()` when you need character-level operations on strings
- **State management**: Bubbletea's state machine pattern (viewMode switching) is straightforward but requires careful routing in `Update()`
- **Undo safety**: Always use `PushSnapshot` before modifications to ensure undo works correctly
- **Error handling**: Search and replace operations should handle empty patterns gracefully (they don't panic, which is good!)
