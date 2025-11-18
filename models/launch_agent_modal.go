package models

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type LaunchAgentModal struct {
	Repos         []string
	SelectedIndex int
	SelectedRepo  string
	Title         string
	Width         int
	Height        int
}

func NewLaunchAgentModal(width, height int) *LaunchAgentModal {
	return &LaunchAgentModal{
		Width:  width,
		Height: height,
	}
}

func (m *LaunchAgentModal) Update(msg tea.Msg) (*LaunchAgentModal, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.SelectedIndex > 0 {
				m.SelectedIndex--
			}
		case "down", "j":
			if m.SelectedIndex < len(m.Repos)-1 {
				m.SelectedIndex++
			}
		case "enter":
			if len(m.Repos) > 0 {
				m.SelectedRepo = m.Repos[m.SelectedIndex]
			}
		}
	}
	return m, nil
}

func (m LaunchAgentModal) View() string {
	if len(m.Repos) == 0 {
		return ModalStyle.Render("No repositories found in $REPO_PATH")
	}

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	title := titleStyle.Render(m.Title)

	var lines []string
	lines = append(lines, title)
	lines = append(lines, "")

	for i, repo := range m.Repos {
		line := ItemStyle.Render("  " + repo)
		if i == m.SelectedIndex {
			line = SelectedStyle.Render("> " + repo)
		}
		lines = append(lines, line)
	}

	lines = append(lines, "")
	lines = append(lines, ItemStyle.Render("Press enter to select, esc to cancel"))

	return ModalStyle.Render(strings.Join(lines, "\n"))
}
