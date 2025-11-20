package models

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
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

	// Left panel - session list
	var lines []string
	for i, session := range m.Sessions {
		line := ItemStyle.Render("  " + session)
		if i == m.SelectedIndex {
			line = SelectedStyle.Render("> " + session)
		}
		lines = append(lines, line)
	}
	leftPanel := strings.Join(lines, "\n")

	// Right panel - file content preview
	var rightPanel string
	if len(m.Sessions) > 0 {
		selectedSession := m.Sessions[m.SelectedIndex]
		content := ReadSessionFile(m.SelectedTask, selectedSession)
		
		// Limit content to reasonable preview size (max 12 lines)
		lines := strings.Split(content, "\n")
		maxLines := 12
		if len(lines) > maxLines {
			lines = lines[:maxLines]
			content = strings.Join(lines, "\n") + "\n... (truncated)"
		}
		
		// Style the preview with a border
		previewStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("244")).
			PaddingLeft(1).
			PaddingRight(1)
		
		rightPanel = previewStyle.Render(content)
	}

	// Combine left and right panels
	leftPanelWidth := 30
	rightPanelWidth := m.Width - leftPanelWidth - 4 // Account for padding

	if rightPanelWidth < 10 {
		// If width is too small, just show the list
		return lipgloss.NewStyle().Render(leftPanel)
	}

	leftStyled := lipgloss.NewStyle().
		Width(leftPanelWidth).
		Render(leftPanel)

	rightStyled := lipgloss.NewStyle().
		Width(rightPanelWidth).
		Render(rightPanel)

	return lipgloss.JoinHorizontal(lipgloss.Top, leftStyled, rightStyled)
}
