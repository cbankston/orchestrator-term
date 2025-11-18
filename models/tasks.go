package models

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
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

	var lines []string
	for i, task := range m.Tasks {
		line := ItemStyle.Render("  " + task)
		if i == m.SelectedIndex {
			line = SelectedStyle.Render("> " + task)
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}
