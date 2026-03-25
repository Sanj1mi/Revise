package main

import (
	"fmt"
	"strings"
)

func (m Model) View() string {
	if m.state == stateMenu {
		return StyleDoc.Render(fmt.Sprintf("auth success (^^) t: %s", m.token[:8]))
	}

	var b strings.Builder
	title := "<Auth>"
	if m.state == stateRegister {
		title = "<Sign-UP>"
	}

	b.WriteString(StyleTitle.Render(title) + "\n")

	b.WriteString("login >" + m.loginInput.View() + "\n")
	b.WriteString("passw >" + m.passwordInput.View() + "\n")

	if m.state == stateRegister {
		b.WriteString("confirm >" + m.confirmInput.View() + "\n")
	}

	submitBtn := "[auth]"
	btnIndex := 2
	if m.state == stateRegister {
		submitBtn = "[create acc]"
		btnIndex = 3
	}

	if m.focusIndex == btnIndex {
		b.WriteString(StyleInputFocused.Render(submitBtn))
	} else {
		b.WriteString(submitBtn)
	}

	switchMsg := "\n\n [tab] - switch mode"
	b.WriteString(StyleInputBlurred.Render(switchMsg))

	if m.err != nil {
		b.WriteString("\n" + StyleError.Render(m.err.Error()))
	}

	return StyleDoc.Render(b.String())
}
