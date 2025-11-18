package models

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type SelectModeModal struct {
	Modes         []string
	SelectedIndex int
	SelectedMode  string
	Title         string
	Width         int
	Height        int
}

func NewSelectModeModal(width, height int) *SelectModeModal {
	return &SelectModeModal{
		Width:  width,
		Height: height,
	}
}

func (m *SelectModeModal) Update(msg tea.Msg) (*SelectModeModal, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.SelectedIndex > 0 {
				m.SelectedIndex--
			}
		case "down", "j":
			if m.SelectedIndex < len(m.Modes)-1 {
				m.SelectedIndex++
			}
		case "enter":
			if len(m.Modes) > 0 {
				m.SelectedMode = m.Modes[m.SelectedIndex]
			}
		}
	}
	return m, nil
}

func (m SelectModeModal) View() string {
	if len(m.Modes) == 0 {
		return ModalStyle.Render("No modes available")
	}

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	title := titleStyle.Render(m.Title)

	var lines []string
	lines = append(lines, title)
	lines = append(lines, "")

	for i, mode := range m.Modes {
		line := ItemStyle.Render("  " + mode)
		if i == m.SelectedIndex {
			line = SelectedStyle.Render("> " + mode)
		}
		lines = append(lines, line)
	}

	lines = append(lines, "")
	lines = append(lines, ItemStyle.Render("Press enter to select, esc to cancel"))

	return ModalStyle.Render(strings.Join(lines, "\n"))
}
