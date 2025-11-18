package models

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type HelpModel struct {
	Width  int
	Height int
}

func NewHelpModel(width, height int) *HelpModel {
	return &HelpModel{
		Width:  width,
		Height: height,
	}
}

func (m *HelpModel) Update(msg tea.Msg) (*HelpModel, tea.Cmd) {
	return m, nil
}

func (m HelpModel) View() string {
	help := `
KEYBOARD SHORTCUTS:

  :             Enter command mode
  ?             Show this help
  q             Quit
  e             Edit (in sessions view)

COMMANDS:

  :tasks        Show tasks view
  :sessions     Show sessions view
  :quit         Exit the application

NAVIGATION:

  j/↓           Move down
  k/↑           Move up
  enter         Select/Execute
  esc           Exit/Cancel
`
	return ItemStyle.Render(strings.TrimSpace(help))
}
