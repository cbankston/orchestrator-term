package main

import (
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"orchestrator-term/models"
)

func main() {
	// Get the executable directory
	ex, err := os.Executable()
	if err != nil {
		panic(err)
	}
	exePath := filepath.Dir(ex)

	// Change to the executable directory
	if err := os.Chdir(exePath); err != nil {
		// If that fails, try the current directory
		if _, err := os.Stat("./tasks"); err != nil {
			fmt.Fprintf(os.Stderr, "Could not find tasks/sessions directories\n")
		}
	}

	m := models.NewRootModel()
	p := tea.NewProgram(m, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}