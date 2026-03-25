package main

import tea "github.com/charmbracelet/bubbletea"

type registerResponseMsg struct {
	err error
}

type loginResponseMsg struct {
	token string
	err   error
}

func (m Model) attemptRegister() tea.Cmd {
	return func() tea.Msg {
		err := m.client.Register(
			m.loginInput.Value(),
			m.passwordInput.Value(),
			m.confirmInput.Value(),
		)
		return registerResponseMsg{err: err}
	}
}

func (m Model) attemptLogin() tea.Cmd {
	return func() tea.Msg {
		token, err := m.client.Login(
			m.loginInput.Value(),
			m.passwordInput.Value(),
		)
		return loginResponseMsg{token: token, err: err}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case registerResponseMsg:
		m.loading = false
		if msg.err != nil {
			m.err = msg.err
			return m, nil
		}
		return m, m.attemptLogin()

	case loginResponseMsg:
		m.loading = false
		if msg.err != nil {
			m.err = msg.err
			return m, nil
		}
		m.token = msg.token
		m.state = stateMenu
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "tab":
			if m.state == stateLogin {
				m.state = stateRegister
			} else {
				m.state = stateLogin
			}
			m.err = nil
			return m, nil
		case "up", "shift+tab":
			m.focusIndex--
			max := 2
			if m.state == stateRegister {
				max = 3
			}
			if m.focusIndex < 0 {
				m.focusIndex = max
			}
		case "down":
			m.focusIndex++
			max := 2
			if m.state == stateRegister {
				max = 3
			}
			if m.focusIndex > max {
				m.focusIndex = 0
			}
		case "enter":
			if !m.loading {
				m.loading = true
				m.err = nil
				if m.state == stateRegister {
					return m, m.attemptRegister()
				}
				return m, m.attemptLogin()
			}
		}
	}

	if m.focusIndex == 0 {
		m.loginInput, cmd = m.loginInput.Update(msg)
		cmds = append(cmds, cmd)
	} else if m.focusIndex == 1 {
		m.passwordInput, cmd = m.passwordInput.Update(msg)
		cmds = append(cmds, cmd)
	} else if m.focusIndex == 2 && m.state == stateRegister {
		m.confirmInput, cmd = m.confirmInput.Update(msg)
		cmds = append(cmds, cmd)
	}

	// Синхроним фокус
	m.loginInput.Blur()
	m.passwordInput.Blur()
	m.confirmInput.Blur()

	if m.focusIndex == 0 {
		m.loginInput.Focus()
	}
	if m.focusIndex == 1 {
		m.passwordInput.Focus()
	}
	if m.focusIndex == 2 && m.state == stateRegister {
		m.confirmInput.Focus()
	}

	return m, tea.Batch(cmds...)
}
