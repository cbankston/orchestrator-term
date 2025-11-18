package models

import (
	tea "github.com/charmbracelet/bubbletea"
)

type CommandModeModel struct {
	Buffer  string
	Entered bool
	Width   int
	Height  int
}

func NewCommandMode(width, height int) *CommandModeModel {
	return &CommandModeModel{
		Width:  width,
		Height: height,
	}
}

func (m *CommandModeModel) Update(msg tea.Msg) (*CommandModeModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			m.Entered = true
			return m, nil
		case "backspace":
			if len(m.Buffer) > 0 {
				m.Buffer = m.Buffer[:len(m.Buffer)-1]
			}
			return m, nil
		default:
			if msg.Runes != nil && len(msg.Runes) > 0 {
				m.Buffer += string(msg.Runes)
			}
		}
	}
	return m, nil
}

func (m CommandModeModel) View() string {
	prompt := ":" + m.Buffer
	return ItemStyle.Render(prompt + " █")
}
