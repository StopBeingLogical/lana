# Phase 3: The UI Model — Bubbletea Integration

## Overview

Phase 3 ties everything together. This is where the Buffer (Phase 1), Filesystem (Phase 2), and Theme (Phase 2) converge into a working terminal application using [Bubbletea](https://github.com/charmbracelet/bubbletea).

## Module Structure

| File | Purpose |
|---|---|
| `internal/ui/model.go` | Bubbletea `Model` — state, `Update()`, `View()`, keybinding routing |
| `cmd/editor/main.go` | Entry point — wires FS, model, and launches Bubbletea |

## Key Design Decisions

### 1. Single `Model` Struct for All State
Bubbletea expects a single struct implementing the `tea.Model` interface (`Init`, `Update`, `View`). We pack all state into one `Model` struct: the buffer, filesystem, view mode, and UI flags.

**Gotcha for Go beginners**: Bubbletea's `Update` method returns `(tea.Model, tea.Cmd)`. The `tea.Model` is the *new* state. Returning `m` (the same pointer) is fine because Bubbletea doesn't expect a copy — it reuses the same struct. However, if you create a new struct, you must return it. This pattern is similar to Redux in JavaScript: you describe state transitions, and Bubbletea handles the render loop.

### 2. View Mode Switching (State Machine)
The editor isn't one big monolithic state — it's a state machine with four modes: `ModeNormal`, `ModeSearch`, `ModeFilePicker`, `ModeSave`. Each mode has its own input handler (`updateNormal`, `updateSearch`, etc.).

**Why this approach?**
- **Separation of concerns**: Navigation keys like `up`/`down` mean different things in the editor vs. the file picker. Having separate handlers prevents giant switch statements.
- **Gotcha for Go beginners**: Switching modes is a simple field assignment (`m.viewMode = ModeSearch`). Bubbletea will call `Update()` again with the next keypress, and the mode switch takes effect immediately. No special "state machine" library needed.

### 3. lipgloss Composition for Rendering
The `View()` method builds the entire screen as a string using `lipgloss` styles and `lipgloss.JoinVertical()`. We don't write raw ANSI escape codes — `lipgloss` handles terminal capabilities and fallbacks.

**Gotcha for Go beginners**: `lipgloss.NewStyle()` creates a new style object. Chaining methods like `.Foreground().Background()` returns new style objects each time. The final style is only applied when you call `.Render(string)`. This makes styles composable and immutable.

### 4. File Opening via CLI and File Picker
The editor supports two ways to open files:
- **CLI**: `lana file.txt` loads the file on startup
- **Interactive**: `Ctrl+O` opens a file picker listing files in the current directory

**Why both?** CLI is the power-user path (scriptable, fast). The file picker is the discoverability path (you don't remember the filename). Both use the same `fs.ReadFile()` and `buf.SetLines()` pipeline internally.

### 5. Save as "Save As"
Currently, `Ctrl+S` saves to the buffer's tracked filename. If no filename is set, it prompts the user (via `ModeSave`) to enter one. This is a simplified "Save As" pattern.

**Gotcha for Go beginners**: In Go, `os.WriteFile` truncates the file by default. There's no "dirty flag" stored in the file — the buffer tracks it via `history.dirtyCount`. After a successful save, we call `ResetModified()` to clear the dirty counter.

## API Surface (UI Layer)

| Method | Description |
|---|---|
| `NewModel(fs, initFile)` | Creates the editor model, optionally loads a file |
| `Init() tea.Cmd` | Bubbletea entry point (no-op for now) |
| `Update(tea.Msg) (tea.Model, tea.Cmd)` | Input handler — routes to mode-specific handlers |
| `View() string` | Renders the full screen as a styled string |

## Keybindings

| Keybinding | Action |
|---|---|
| `↑/↓/←/→` | Move cursor (wraps between lines) |
| `Home/End` | Jump to start/end of line |
| `Shift+Arrows` | Start/update text selection |
| `Backspace` | Delete character left (or merge lines at line start) |
| `Delete` | Delete character right |
| `Enter` | Insert newline |
| `Ctrl+Z` | Undo |
| `Ctrl+Y` | Redo |
| `Ctrl+S` | Save file |
| `Ctrl+Q` | Quit |
| `Ctrl+F` | Enter search mode |
| `Ctrl+O` | Open file picker |

## Next Steps

Phase 4 will implement:
- **Search & Replace** — actual search logic using Go's `strings` package, with text highlighting in the view
- **Better status bar** — persist status messages across frames (currently only shown for 3 frames)
- **Tab-to-space conversion** — configurable tab width (set to 4 per your preferences)
- **Error handling polish** — graceful handling of file permission errors, large files, etc.
