package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"lana/internal/filesystem"
	"lana/internal/ui"
)

func main() {
	// Determine initial file from CLI argument
	initFile := ""
	if len(os.Args) > 1 {
		initFile = os.Args[1]
	}

	// Initialize filesystem abstraction
	fs := filesystem.NewLocalFS()

	// Create editor model
	model := ui.NewModel(fs, initFile)

	// Launch Bubbletea
	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
