package models

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type DeleteConfirmationModal struct {
	Title       string
	FileName    string
	TaskName    string
	Width       int
	Height      int
	SelectedOption int // 0 = No, 1 = Yes
	Confirmed   bool
	Cancelled   bool
}

func NewDeleteConfirmationModal(width, height int) *DeleteConfirmationModal {
	return &DeleteConfirmationModal{
		Width:          width,
		Height:         height,
		Title:          "Delete File",
		SelectedOption: 0, // Default to "No"
	}
}

func (m *DeleteConfirmationModal) SetFile(taskName, fileName string) {
	m.TaskName = taskName
	m.FileName = fileName
	m.SelectedOption = 0 // Default to "No"
	m.Confirmed = false
	m.Cancelled = false
}

func (m *DeleteConfirmationModal) Update(msg tea.Msg) (*DeleteConfirmationModal, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "left", "h":
			if m.SelectedOption > 0 {
				m.SelectedOption--
			}
		case "right", "l":
			if m.SelectedOption < 1 {
				m.SelectedOption++
			}
		case "enter":
			if m.SelectedOption == 1 {
				m.Confirmed = true
			} else {
				m.Cancelled = true
			}
		case "esc":
			m.Cancelled = true
		}
	}
	return m, nil
}

func (m DeleteConfirmationModal) View() string {
	var lines []string

	lines = append(lines, "")
	lines = append(lines, lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("─ Delete File ─"))
	lines = append(lines, "")

	lines = append(lines, lipgloss.NewStyle().Render("Are you sure you want to delete?"))
	lines = append(lines, "")
	lines = append(lines, lipgloss.NewStyle().Foreground(lipgloss.Color("244")).Render(m.FileName))
	lines = append(lines, "")

	// Render Yes/No buttons
	noStyle := lipgloss.NewStyle()
	yesStyle := lipgloss.NewStyle()

	if m.SelectedOption == 0 {
		noStyle = noStyle.Foreground(lipgloss.Color("226")).Bold(true) // Yellow, bold
	} else {
		noStyle = noStyle.Foreground(lipgloss.Color("244")) // Dark gray
	}

	if m.SelectedOption == 1 {
		yesStyle = yesStyle.Foreground(lipgloss.Color("226")).Bold(true) // Yellow, bold
	} else {
		yesStyle = yesStyle.Foreground(lipgloss.Color("244")) // Dark gray
	}

	buttons := noStyle.Render("No") + "  " + yesStyle.Render("Yes")
	lines = append(lines, buttons)

	lines = append(lines, "")
	lines = append(lines, lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("Left/Right or H/L to choose | Enter to confirm | Esc to cancel"))

	content := strings.Join(lines, "\n")

	// Center the modal
	width := m.Width
	height := m.Height
	modalWidth := 50

	padding := lipgloss.NewStyle().
		Width(width).
		Height(height).
		AlignHorizontal(lipgloss.Center).
		AlignVertical(lipgloss.Center).
		Render(
			lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				Padding(1, 2).
				Width(modalWidth).
				Render(content),
		)

	return padding
}
