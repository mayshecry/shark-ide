package main

import (
	"fmt"
	"os"

	"shark-ide/internals/ai"
	"shark-ide/internals/gui"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	ai.EnsureModel()
	p := tea.NewProgram(gui.NewModel(), tea.WithAltScreen(), tea.WithMouseCellMotion())

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error starting Shark-IDE: %v\n", err)
		os.Exit(1)
	}
}
