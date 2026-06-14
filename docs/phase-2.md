# Phase 2: Filesystem & Theme

## Overview

Phase 2 introduces two critical cross-cutting concerns: **file I/O** and **visual theming**. These modules are designed with interfaces and pure data structures so they can be swapped or extended without touching the core buffer logic or UI rendering.

## Module Structure

| File | Purpose |
|---|---|
| `internal/filesystem/filesystem.go` | Abstraction layer for file operations (read/write/list) |
| `internal/theme/theme.go` | Tokyo Night color palette and pre-styled `lipgloss` styles |

## Key Design Decisions

### 1. Interface-Based Filesystem Abstraction
The `Filesystem` interface defines four methods: `ReadFile`, `WriteFile`, `ListDir`, and `Abs`. `LocalFS` implements it using the standard `os` package.

**Why an interface?**
- **Testability**: You can inject a mock filesystem (e.g., `os.File` replaced with an in-memory map) for unit testing the UI layer without touching disk.
- **Extensibility**: Adding "Cloud Save" or "Git-backed storage" later only requires a new implementation of the interface. The UI never needs to know the difference.
- **Gotcha for Go beginners**: In Go, implicit interface satisfaction means you don't write `implements Filesystem`. If a type has all the methods, it satisfies the interface. This is powerful but can hide bugs if method signatures don't match exactly. Always check with `var _ Filesystem = (*LocalFS)(nil)` in real projects (we'll add this in later phases).

**Why skip directories in `ListDir`?** For the MVP file picker, we only want to show actual files. The UI layer can request directory filtering if needed later.

### 2. Tokyo Night Color Palette via `lipgloss`
We define hex color constants and wrap them in `lipgloss.Color` values inside a `Palette` struct. Pre-built styles (`StatusStyle`, `TitleStyle`, etc.) provide consistent, reusable formatting.

**Why hex over ANSI?** Tokyo Night is designed for true-color (24-bit) terminals. Hex codes like `#1a1b26` map exactly to the intended shades. `lipgloss` automatically falls back to safe ANSI colors if the terminal doesn't support true color.

**Gotcha for Go beginners**: `lipgloss` styles are immutable. Every method call (e.g., `.Foreground(...)`) returns a *new* style instance. This is intentional—it makes styles thread-safe and predictable. You must assign the result back to a variable or use it in a composition chain.

**Why pre-define styles?** Centralizing styles prevents "style drift" where different parts of the UI use slightly different colors or borders. It also makes switching themes trivial later (just swap the palette struct).

## Integration Notes

- The `Buffer` module (Phase 1) now has a `filename` field that ties into `Filesystem`.
- The `Theme` module will be consumed by the UI layer (Phase 3) via `lipgloss` composition.
- Both modules follow Go's `internal/` convention, meaning they are only importable within the `lana` module. External packages cannot depend on them, enforcing architectural boundaries.

## Next Steps

Phase 3 will implement:
- `internal/ui/model.go` — Bubbletea model (state management)
- `internal/ui/view.go` — Rendering logic combining Buffer + Theme
- `internal/ui/actions.go` — Keybinding mappings and command routing
- `cmd/editor/main.go` — Entry point wiring everything together

The UI layer will depend on both `buffer` and `theme`, and accept `filesystem` via dependency injection.
