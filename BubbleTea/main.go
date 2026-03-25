package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

type model struct {
	choices  []string
	pointer  int
	selected map[int]struct{}
}

func initBubble() model {
	return model{
		choices:  []string{"cxz", "anime..", "good(^^)"},
		selected: make(map[int]struct{}),
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "up", "k":
			if m.pointer > 0 {
				m.pointer--
			}
		case "down", "j":
			if m.pointer < len(m.choices) {
				m.pointer++
			}
		case "enter", " ":
			_, ok := m.selected[m.pointer]
			if ok {
				delete(m.selected, m.pointer)
			} else {
				m.selected[m.pointer] = struct{}{}
			}
		}
	}
	return m, nil
}

func (m model) View() string {
	s := "cXz.core (x-x)\n"

	for i, choice := range m.choices {
		ptr := "   "
		if m.pointer == i {
			ptr = "-->"
		}

		checked := " "
		if _, ok := m.selected[i]; ok {
			checked = "x"
		}

		s += fmt.Sprintf("%s [%s] %s\n", ptr, checked, choice)
	}

	s += "\n qiut... [ret] [q]\n"
	return s
}

func main() {
	p := tea.NewProgram(initBubble())
	if err := p.Start(); err != nil {
		fmt.Printf("Alas, ... (x-x)")
		os.Exit(1)
	}
}
