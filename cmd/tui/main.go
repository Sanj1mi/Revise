package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	client := NewAPIClient("http://localhost:1488")

	m := InitialModel(client)

	p := tea.NewProgram(m, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		fmt.Printf("error during TUI run... %v", err)
		os.Exit(1)
	}
}
