package models

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type SessionsModel struct {
	Sessions              []string
	SelectedIndex         int
	SelectedTask          string
	OpenModal             bool
	OpenCopyFileModal     bool
	OpenDeleteConfirm     bool
	Width                 int
	Height                int
}

func NewSessionsModel(width, height int) *SessionsModel {
	return &SessionsModel{
		Width:  width,
		Height: height,
	}
}

func (m *SessionsModel) LoadForTask(taskName string) {
	m.SelectedTask = taskName
	m.Sessions = LoadSessionsForTask(taskName)
	m.SelectedIndex = 0
}

func (m *SessionsModel) Update(msg tea.Msg) (*SessionsModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.SelectedIndex > 0 {
				m.SelectedIndex--
			}
		case "down", "j":
			if m.SelectedIndex < len(m.Sessions)-1 {
				m.SelectedIndex++
			}
		case "enter":
			if len(m.Sessions) > 0 {
				m.OpenModal = true
			}
		case "e":
			if len(m.Sessions) > 0 {
				return m, EditFileCmd(m.SelectedTask, m.Sessions[m.SelectedIndex])
			}
		case "c":
			if len(m.Sessions) > 0 {
				m.OpenCopyFileModal = true
			}
		case "d":
			if len(m.Sessions) > 0 {
				m.OpenDeleteConfirm = true
			}
		}
	}
	return m, nil
}

func (m SessionsModel) View() string {
	if len(m.Sessions) == 0 {
		return ItemStyle.Render("(no sessions)")
	}

	var lines []string
	for i, session := range m.Sessions {
		line := ItemStyle.Render("  " + session)
		if i == m.SelectedIndex {
			line = SelectedStyle.Render("> " + session)
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}
