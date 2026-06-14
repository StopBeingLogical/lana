# Lana Editor

A cross-platform terminal text editor written in Go, built with [Bubbletea](https://github.com/charmbracelet/bubbletea) and [Lipgloss](https://github.com/charmbracelet/lipgloss).

## ✨ Features

- **TUI Interface** — Full-screen, keyboard-driven editing experience
- **Cross-platform** — Works on macOS, Linux, and Windows (via WSL/terminal emulators)
- **Undo/Redo** — History stack supporting up to 500 operations
- **Search & Replace** — Forward search, single-replace, and batch-replace all occurrences
- **File Picker** — Interactive file selection via `Ctrl+O`
- **Save As** — Save current buffer to a new or existing file via `Ctrl+S`
- **Unicode Safe** — Search and replace operate on `[]rune` for correct multi-byte character handling
- **Tokyo Night Theme** — Styled with a baked-in Tokyo Night color palette
- **Modular Architecture** — Clean separation of concerns across buffer, filesystem, UI, and theme modules

## 🚀 Quick Start

### Prerequisites
- Go 1.22+
- A terminal emulator (not required, but TTY mode is recommended)

### Running

```bash
# Run directly
go run ./cmd/editor/

# Or open a specific file
go run ./cmd/editor/ myfile.txt

# Build a binary
go build -o lana ./cmd/editor/
./lana
```

### Building from Source

```bash
git clone http://192.168.3.174:3000/bobby/lana.git
cd lana
go build -o lana ./cmd/editor/
./lana
```

## ⌨️ Keybindings

| Keybinding | Action |
|------------|--------|
| `↑` `↓` `←` `→` | Move cursor |
| `Home` / `End` | Jump to start/end of line |
| `Shift` + `Arrow` | Start/update selection |
| `Backspace` | Delete left |
| `Delete` | Delete right |
| `Enter` | Insert newline |
| `Ctrl+S` | Save file |
| `Ctrl+O` | Open file picker |
| `Ctrl+F` | Enter search mode |
| `Ctrl+H` | Enter replace mode |
| `Ctrl+D` (in replace) | Replace all occurrences |
| `Ctrl+Z` | Undo |
| `Ctrl+Y` | Redo |
| `Ctrl+Q` | Quit |

## 📁 Project Structure

```
cmd/editor/         # Application entry point
internal/
  buffer/           # In-memory document buffer, undo/redo, search
  filesystem/       # File I/O abstraction
  theme/            # Styling & color definitions
  ui/               # Bubbletea model, rendering, state management
docs/               # Phase-by-phase development documentation
go.mod              # Go module definition
go.sum              # Dependency checksums
```

## 🧪 Testing

```bash
go test ./... -v
```

Current test coverage: **14/14 passing** (buffer operations, search, replace, undo/redo)

## 📖 Development Phases

This project was built incrementally over 4 phases:

1. **Buffer Engine** — Core document model, line storage, cursor management, undo/redo history
2. **Filesystem & Theme** — File I/O abstraction, Tokyo Night color scheme
3. **UI Model** — Bubbletea integration, state machine (Normal/Search/Save/FilePicker), rendering
4. **Search & Replace** — Forward search, single/batch replace, match tracking

See `docs/phase-*.md` for detailed architecture notes and Go beginner tips.

## 🔮 Planned Enhancements

- [ ] Visual match highlighting (all matches highlighted in editor)
- [ ] Case sensitivity toggle
- [ ] Incremental search (live results as you type)
- [ ] Regular expression support
- [ ] Search history
- [ ] Improved file picker (path navigation, file type filtering)
- [ ] Tab/multiple file support
- [ ] Word wrap toggle

## 📄 License

MIT License — feel free to use, modify, and distribute.

---

*Built with ❤️ using Go + Bubbletea*
