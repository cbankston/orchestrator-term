package models

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type SelectSubagentModal struct {
	Subagents        []string
	SelectedIndex    int
	SelectedSubagent string
	Title            string
	Width            int
	Height           int
}

func NewSelectSubagentModal(width, height int) *SelectSubagentModal {
	return &SelectSubagentModal{
		Width:  width,
		Height: height,
	}
}

func (m *SelectSubagentModal) Update(msg tea.Msg) (*SelectSubagentModal, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.SelectedIndex > 0 {
				m.SelectedIndex--
			}
		case "down", "j":
			if m.SelectedIndex < len(m.Subagents)-1 {
				m.SelectedIndex++
			}
		case "enter":
			if len(m.Subagents) > 0 {
				m.SelectedSubagent = m.Subagents[m.SelectedIndex]
			}
		}
	}
	return m, nil
}

func (m SelectSubagentModal) View() string {
	if len(m.Subagents) == 0 {
		return ModalStyle.Render("No subagents available")
	}

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	title := titleStyle.Render(m.Title)

	var lines []string
	lines = append(lines, title)
	lines = append(lines, "")

	for i, subagent := range m.Subagents {
		line := ItemStyle.Render("  " + subagent)
		if i == m.SelectedIndex {
			line = SelectedStyle.Render("> " + subagent)
		}
		lines = append(lines, line)
	}

	lines = append(lines, "")
	lines = append(lines, ItemStyle.Render("Press enter to select, esc to cancel"))

	return ModalStyle.Render(strings.Join(lines, "\n"))
}
