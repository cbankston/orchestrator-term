package models

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type TasksModel struct {
	Tasks         []string
	SelectedIndex int
	Selected      bool
	Width         int
	Height        int
}

func NewTasksModel(width, height int) *TasksModel {
	return &TasksModel{
		Width:  width,
		Height: height,
		Tasks:  LoadFilesFromDirectory("./tasks"),
	}
}

func (m *TasksModel) LoadTasks() {
	m.Tasks = LoadFilesFromDirectory("./tasks")
	m.SelectedIndex = 0
}

func (m *TasksModel) Update(msg tea.Msg) (*TasksModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.SelectedIndex > 0 {
				m.SelectedIndex--
			}
		case "down", "j":
			if m.SelectedIndex < len(m.Tasks)-1 {
				m.SelectedIndex++
			}
		case "enter":
			if len(m.Tasks) > 0 {
				m.Selected = true
			}
		}
	}
	return m, nil
}

func (m TasksModel) View() string {
	if len(m.Tasks) == 0 {
		return ItemStyle.Render("(no tasks)")
	}

	// Left panel - task list
	var lines []string
	for i, task := range m.Tasks {
		line := ItemStyle.Render("  " + task)
		if i == m.SelectedIndex {
			line = SelectedStyle.Render("> " + task)
		}
		lines = append(lines, line)
	}
	leftPanel := strings.Join(lines, "\n")

	// Right panel - file content preview
	var rightPanel string
	if len(m.Tasks) > 0 {
		selectedTask := m.Tasks[m.SelectedIndex]
		content := ReadTaskFile(selectedTask)
		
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
