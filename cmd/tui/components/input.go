// Package components ... AHHHHHHHHHHH
package components

import (
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
)

func MakeInput(placeholder string, isSecure bool, accentColor lipgloss.Color) textinput.Model {
	t := textinput.New()
	t.Placeholder = placeholder
	t.Prompt = "  "

	if isSecure {
		t.EchoMode = textinput.EchoPassword
		t.EchoCharacter = '*'
	}

	t.PromptStyle = lipgloss.NewStyle().Foreground(accentColor)
	t.TextStyle = lipgloss.NewStyle().Foreground(accentColor)

	return t
}
