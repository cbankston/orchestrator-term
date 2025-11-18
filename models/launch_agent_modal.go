package models

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type LaunchAgentFormData struct {
	WorktreeName string
	Mode         string
	Repo         string
	Subagent     string
}

type LaunchAgentModal struct {
	Title              string
	Width              int
	Height             int
	FormData           LaunchAgentFormData
	Fields             []string // worktree-name, mode, repo, subagent
	SelectedFieldIndex int
	ActiveModalType    string // "" for form, "repo", "mode", "subagent"

	// For field input (worktree-name)
	WorktreeInput string

	// References to sub-modals
	RepoModal       *SelectRepoModal
	ModeModal       *SelectModeModal
	SubagentModal   *SelectSubagentModal
}

func NewLaunchAgentModal(width, height int) *LaunchAgentModal {
	return &LaunchAgentModal{
		Width:              width,
		Height:             height,
		Fields:             []string{"worktree-name", "mode", "repo", "subagent"},
		SelectedFieldIndex: 0,
		RepoModal:          NewSelectRepoModal(width, height),
		ModeModal:          NewSelectModeModal(width, height),
		SubagentModal:      NewSelectSubagentModal(width, height),
	}
}

func (m *LaunchAgentModal) Update(msg tea.Msg) (*LaunchAgentModal, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		// Handle active modal input
		if m.ActiveModalType != "" {
			switch m.ActiveModalType {
			case "repo":
				m.RepoModal, _ = m.RepoModal.Update(msg)
				if msg.String() == "enter" && m.RepoModal.SelectedRepo != "" {
					m.FormData.Repo = m.RepoModal.SelectedRepo
					m.ActiveModalType = ""
					m.RepoModal.SelectedRepo = ""
				} else if msg.String() == "esc" {
					m.ActiveModalType = ""
				}

			case "mode":
				m.ModeModal, _ = m.ModeModal.Update(msg)
				if msg.String() == "enter" && m.ModeModal.SelectedMode != "" {
					m.FormData.Mode = m.ModeModal.SelectedMode
					m.ActiveModalType = ""
					m.ModeModal.SelectedMode = ""
				} else if msg.String() == "esc" {
					m.ActiveModalType = ""
				}

			case "subagent":
				m.SubagentModal, _ = m.SubagentModal.Update(msg)
				if msg.String() == "enter" && m.SubagentModal.SelectedSubagent != "" {
					m.FormData.Subagent = m.SubagentModal.SelectedSubagent
					m.ActiveModalType = ""
					m.SubagentModal.SelectedSubagent = ""
				} else if msg.String() == "esc" {
					m.ActiveModalType = ""
				}
			}
			return m, nil
		}

		// Handle form input
		switch msg.String() {
		case "up", "k":
			if m.SelectedFieldIndex > 0 {
				m.SelectedFieldIndex--
			}

		case "down", "j":
			// +2 for OK and Cancel buttons
			if m.SelectedFieldIndex < len(m.Fields)+1 {
				m.SelectedFieldIndex++
			}

		case "enter":
			field := m.getSelectedField()
			if field == "ok" {
				// Form submitted
				return m, nil
			} else if field == "cancel" {
				// Form cancelled
				return m, nil
			} else if field == "mode" || field == "repo" || field == "subagent" {
				// Open the appropriate modal
				m.openModal(field)
			}

		case "tab":
			// Move to next field
			if m.SelectedFieldIndex < len(m.Fields)+1 {
				m.SelectedFieldIndex++
			} else {
				m.SelectedFieldIndex = 0
			}

		case "shift+tab":
			// Move to previous field
			if m.SelectedFieldIndex > 0 {
				m.SelectedFieldIndex--
			} else {
				m.SelectedFieldIndex = len(m.Fields) + 1
			}

		default:
			// Handle text input for worktree-name field
			if m.SelectedFieldIndex == 0 { // worktree-name field
				if msg.String() == "backspace" {
					if len(m.WorktreeInput) > 0 {
						m.WorktreeInput = m.WorktreeInput[:len(m.WorktreeInput)-1]
					}
				} else if len(msg.String()) == 1 && msg.String() >= "a" && msg.String() <= "z" ||
					msg.String() >= "A" && msg.String() <= "Z" ||
					msg.String() >= "0" && msg.String() <= "9" ||
					msg.String() == "-" || msg.String() == "_" {
					m.WorktreeInput += msg.String()
					m.FormData.WorktreeName = m.WorktreeInput
				}
			}
		}
	}
	return m, nil
}

func (m *LaunchAgentModal) openModal(modalType string) {
	// Reset the modal selection
	if modalType == "repo" {
		m.RepoModal.SelectedIndex = 0
		m.RepoModal.SelectedRepo = ""
	} else if modalType == "mode" {
		m.ModeModal.SelectedIndex = 0
		m.ModeModal.SelectedMode = ""
	} else if modalType == "subagent" {
		m.SubagentModal.SelectedIndex = 0
		m.SubagentModal.SelectedSubagent = ""
	}

	m.ActiveModalType = modalType
}

func (m *LaunchAgentModal) getSelectedField() string {
	if m.SelectedFieldIndex < len(m.Fields) {
		return m.Fields[m.SelectedFieldIndex]
	} else if m.SelectedFieldIndex == len(m.Fields) {
		return "ok"
	}
	return "cancel"
}

func (m LaunchAgentModal) View() string {
	if m.ActiveModalType != "" {
		switch m.ActiveModalType {
		case "repo":
			return m.RepoModal.View()
		case "mode":
			return m.ModeModal.View()
		case "subagent":
			return m.SubagentModal.View()
		}
	}

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	title := titleStyle.Render(m.Title)

	var lines []string
	lines = append(lines, title)
	lines = append(lines, "")

	// Render form fields
	for i, field := range m.Fields {
		var value string
		var inputField string

		switch field {
		case "worktree-name":
			value = m.FormData.WorktreeName
			if m.SelectedFieldIndex == i {
				inputField = fmt.Sprintf("│ %s │", m.WorktreeInput)
				if m.SelectedFieldIndex == i {
					inputField = SelectedStyle.Render(inputField)
				}
			} else {
				inputField = fmt.Sprintf("  %s", m.WorktreeInput)
			}

		case "mode":
			value = m.FormData.Mode
			if value == "" {
				value = "[Choose Mode]"
			}
			inputField = fmt.Sprintf("  %s", value)
			if m.SelectedFieldIndex == i {
				inputField = SelectedStyle.Render("> " + value)
			}

		case "repo":
			value = m.FormData.Repo
			if value == "" {
				value = "[Choose Repo]"
			}
			inputField = fmt.Sprintf("  %s", value)
			if m.SelectedFieldIndex == i {
				inputField = SelectedStyle.Render("> " + value)
			}

		case "subagent":
			value = m.FormData.Subagent
			if value == "" {
				value = "[Choose Subagent]"
			}
			inputField = fmt.Sprintf("  %s", value)
			if m.SelectedFieldIndex == i {
				inputField = SelectedStyle.Render("> " + value)
			}
		}

		lines = append(lines, ItemStyle.Render(fmt.Sprintf("%s:", field)))
		lines = append(lines, inputField)
		lines = append(lines, "")
	}

	// Render buttons
	okButton := "[ OK ]"
	cancelButton := "[ CANCEL ]"

	if m.SelectedFieldIndex == len(m.Fields) {
		okButton = SelectedStyle.Render("> " + okButton)
	} else {
		okButton = ItemStyle.Render("  " + okButton)
	}

	if m.SelectedFieldIndex == len(m.Fields)+1 {
		cancelButton = SelectedStyle.Render("> " + cancelButton)
	} else {
		cancelButton = ItemStyle.Render("  " + cancelButton)
	}

	lines = append(lines, okButton)
	lines = append(lines, cancelButton)

	return ModalStyle.Render(strings.Join(lines, "\n"))
}
