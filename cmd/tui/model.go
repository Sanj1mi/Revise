package main

import (
	"revise/cmd/tui/components"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type sessionState int

const (
	stateLogin    sessionState = iota
	stateRegister sessionState = iota
	stateMenu
)

type Model struct {
	state  sessionState
	client *APIClient

	loginInput    textinput.Model
	passwordInput textinput.Model
	confirmInput  textinput.Model

	focusIndex int
	loading    bool
	token      string
	err        error
}

func (m Model) Init() tea.Cmd {
	return nil
}

func InitialModel(client *APIClient) Model {
	l := components.MakeInput("login", false, accentColor)
	l.Focus()

	p := components.MakeInput("password", true, accentColor)
	c := components.MakeInput("confirm password", true, accentColor)

	return Model{
		state:         stateLogin,
		client:        client,
		loginInput:    l,
		passwordInput: p,
		confirmInput:  c,
	}
}
