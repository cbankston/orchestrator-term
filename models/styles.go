package models

import (
	"github.com/charmbracelet/lipgloss"
)

var (
	DocStyle    = lipgloss.NewStyle().Padding(1, 2)
	TitleStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212")).Padding(0, 1)
	BorderStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(1).BorderForeground(lipgloss.Color("212"))
	ItemStyle   = lipgloss.NewStyle().Padding(0, 2)
	SelectedStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("212")).
		Bold(true).
		Padding(0, 1).
		MarginLeft(1)
	ModalStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("205")).
		Padding(1, 2).
		MarginTop(2).
		MarginLeft(4).
		Width(60)
)
