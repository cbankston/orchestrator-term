package models

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type CopyFileModal struct {
	Title       string
	Width       int
	Height      int
	Input       string
	SourceFile  string
	TaskName    string
	Confirmed   bool
	Cancelled   bool
}

func NewCopyFileModal(width, height int) *CopyFileModal {
	return &CopyFileModal{
		Width:  width,
		Height: height,
		Title:  "Copy File",
	}
}

func (m *CopyFileModal) SetSource(taskName, sourceFile string) {
	m.TaskName = taskName
	m.SourceFile = sourceFile
	m.Input = ""
	m.Confirmed = false
	m.Cancelled = false
}

func (m *CopyFileModal) Update(msg tea.Msg) (*CopyFileModal, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			if m.Input != "" {
				m.Confirmed = true
			}
		case "esc":
			m.Cancelled = true
		case "backspace":
			if len(m.Input) > 0 {
				m.Input = m.Input[:len(m.Input)-1]
			}
		default:
			if len(msg.String()) == 1 && msg.String() >= " " && msg.String() <= "~" {
				m.Input += msg.String()
			}
		}
	}
	return m, nil
}

func (m CopyFileModal) View() string {
	// Create a styled modal
	var lines []string

	lines = append(lines, "")
	lines = append(lines, lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("─ Copy File ─"))
	lines = append(lines, "")

	lines = append(lines, lipgloss.NewStyle().Render("Source: ")+lipgloss.NewStyle().Foreground(lipgloss.Color("244")).Render(m.SourceFile))
	lines = append(lines, "")
	lines = append(lines, lipgloss.NewStyle().Render("New filename:"))

	// Input field with cursor
	inputField := m.Input + "│"
	lines = append(lines, lipgloss.NewStyle().Foreground(lipgloss.Color("39")).Render(inputField))

	lines = append(lines, "")
	lines = append(lines, lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("Enter to confirm | Esc to cancel"))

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
