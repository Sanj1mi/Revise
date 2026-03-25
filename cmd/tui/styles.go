package main

import "github.com/charmbracelet/lipgloss"

var (
	accentColor = lipgloss.Color("205")
	grayColor   = lipgloss.Color("240")
	errorColor  = lipgloss.Color("196")

	StyleTitle = lipgloss.NewStyle().
			Foreground(accentColor).
			Bold(true).
			MarginBottom(1)

	StyleInputFocused = lipgloss.NewStyle().Foreground(accentColor)
	StyleInputBlurred = lipgloss.NewStyle().Foreground(grayColor)

	StyleDoc = lipgloss.NewStyle().Padding(1, 2)

	StyleError = lipgloss.NewStyle().
			Foreground(errorColor).
			Italic(true).
			Bold(true)
)
