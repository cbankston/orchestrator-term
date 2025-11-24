package models

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	ViewTasks       = "tasks"
	ViewSessions    = "sessions"
	ViewHelp        = "help"
	ViewModal       = "modal"
	ViewCopyFileModal = "copy-file-modal"
	ViewDeleteConfirm = "delete-confirm-modal"
)

type EditorFinishedMsg struct {
	Err error
}

type FileCopiedMsg struct {
	SourceFile    string
	DestFile      string
	Err           error
}

type FileDeletedMsg struct {
	FileName string
	Err      error
}

type LaunchAgentFormSubmittedMsg struct {
	FormData LaunchAgentFormData
}

type RootModel struct {
	CurrentView           string
	CommandMode           *CommandModeModel
	TasksView             *TasksModel
	SessionsView          *SessionsModel
	HelpView              *HelpModel
	LaunchAgentModalView  *LaunchAgentModal
	CopyFileModalView     *CopyFileModal
	DeleteConfirmModal    *DeleteConfirmationModal
	Width                 int
	Height                int
	InCommandMode         bool
}

func NewRootModel() RootModel {
	width, height := 80, 24 // Default size, will be updated by tea.WindowSizeMsg

	return RootModel{
		CurrentView:          ViewTasks,
		CommandMode:          NewCommandMode(width, height),
		TasksView:            NewTasksModel(width, height),
		SessionsView:         NewSessionsModel(width, height),
		HelpView:             NewHelpModel(width, height),
		LaunchAgentModalView: NewLaunchAgentModal(width, height),
		CopyFileModalView:    NewCopyFileModal(width, height),
		DeleteConfirmModal:   NewDeleteConfirmationModal(width, height),
		Width:                width,
		Height:               height,
		InCommandMode:        false,
	}
}

func (m RootModel) Init() tea.Cmd {
	return nil
}

func (m RootModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		// Update all submodels with new size
		m.CommandMode.Width = msg.Width
		m.CommandMode.Height = msg.Height
		m.TasksView.Width = msg.Width
		m.TasksView.Height = msg.Height
		m.SessionsView.Width = msg.Width
		m.SessionsView.Height = msg.Height
		m.HelpView.Width = msg.Width
		m.HelpView.Height = msg.Height
		m.LaunchAgentModalView.Width = msg.Width
		m.LaunchAgentModalView.Height = msg.Height
		m.CopyFileModalView.Width = msg.Width
		m.CopyFileModalView.Height = msg.Height
		m.DeleteConfirmModal.Width = msg.Width
		m.DeleteConfirmModal.Height = msg.Height
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit

		case ":":
			if !m.InCommandMode && m.CurrentView != ViewModal {
				m.InCommandMode = true
				m.CommandMode.Buffer = ""
				return m, nil
			}

		case "esc":
			if m.InCommandMode {
				m.InCommandMode = false
				return m, nil
			}
			if m.CurrentView == ViewModal {
				m.CurrentView = ViewSessions
				return m, nil
			}
			if m.CurrentView == ViewSessions {
				m.CurrentView = ViewTasks
				return m, nil
			}
			if m.CurrentView == ViewHelp {
				m.CurrentView = ViewTasks
				return m, nil
			}

		case "?":
			if !m.InCommandMode && m.CurrentView != ViewModal {
				m.CurrentView = ViewHelp
				return m, nil
			}
		}

		// Route to appropriate submodel
		if m.InCommandMode {
			var cmd tea.Cmd
			m.CommandMode, cmd = m.CommandMode.Update(msg)
			if m.CommandMode.Entered {
				// Process command
				m = m.processCommand(m.CommandMode.Buffer)
				m.InCommandMode = false
				m.CommandMode.Buffer = ""
				m.CommandMode.Entered = false
			}
			return m, cmd
		}

		switch m.CurrentView {
		case ViewTasks:
			var cmd tea.Cmd
			m.TasksView, cmd = m.TasksView.Update(msg)
			if m.TasksView.Selected {
				task := m.TasksView.Tasks[m.TasksView.SelectedIndex]
				m.CurrentView = ViewSessions
				m.SessionsView.LoadForTask(task)
				m.TasksView.Selected = false
			}
			return m, cmd

		case ViewSessions:
			var cmd tea.Cmd
			m.SessionsView, cmd = m.SessionsView.Update(msg)
			if m.SessionsView.OpenModal {
				// Load repos, modes, and subagents, then open modal
				repos := LoadRepositories()
				modes := []string{"agent", "ask", "edit"}
				subagents := []string{"agent-1", "agent-2", "agent-3"}

				m.LaunchAgentModalView.RepoModal.Repos = repos
				m.LaunchAgentModalView.RepoModal.Title = "Select Repository"
				m.LaunchAgentModalView.ModeModal.Modes = modes
				m.LaunchAgentModalView.ModeModal.Title = "Select Mode"
				m.LaunchAgentModalView.SubagentModal.Subagents = subagents
				m.LaunchAgentModalView.SubagentModal.Title = "Select Subagent"

				// Generate default worktree name from task and session
				task := m.SessionsView.SelectedTask
				session := m.SessionsView.Sessions[m.SessionsView.SelectedIndex]
				defaultWorktreeName := generateWorktreeName(task, session)

				m.LaunchAgentModalView.Title = fmt.Sprintf("Launch Agent for %s", session)
				m.LaunchAgentModalView.SelectedFieldIndex = 0
				m.LaunchAgentModalView.WorktreeInput = defaultWorktreeName
				m.LaunchAgentModalView.FormData = LaunchAgentFormData{
					WorktreeName: defaultWorktreeName,
					Mode:         "agent",
					Subagent:     "agent-1",
				}

				m.CurrentView = ViewModal
				m.SessionsView.OpenModal = false
			}
			if m.SessionsView.OpenCopyFileModal {
				// Open copy file modal
				m.CopyFileModalView.SetSource(m.SessionsView.SelectedTask, m.SessionsView.Sessions[m.SessionsView.SelectedIndex])
				m.CurrentView = ViewCopyFileModal
				m.SessionsView.OpenCopyFileModal = false
			}
			if m.SessionsView.OpenDeleteConfirm {
				// Open delete confirmation modal
				m.DeleteConfirmModal.SetFile(m.SessionsView.SelectedTask, m.SessionsView.Sessions[m.SessionsView.SelectedIndex])
				m.CurrentView = ViewDeleteConfirm
				m.SessionsView.OpenDeleteConfirm = false
			}
			return m, cmd

		case ViewHelp:
			m.HelpView, _ = m.HelpView.Update(msg)
			return m, nil

		case ViewCopyFileModal:
			var cmd tea.Cmd
			m.CopyFileModalView, cmd = m.CopyFileModalView.Update(msg)
			if m.CopyFileModalView.Confirmed {
				// Copy the file
				newFileName := m.CopyFileModalView.Input
				cmd = CopyFileCmd(m.CopyFileModalView.TaskName, m.CopyFileModalView.SourceFile, newFileName)
				m.CurrentView = ViewSessions
				m.CopyFileModalView.Confirmed = false
				m.CopyFileModalView.Input = ""
				return m, cmd
			} else if m.CopyFileModalView.Cancelled {
				// Cancel and go back to sessions view
				m.CurrentView = ViewSessions
				m.CopyFileModalView.Cancelled = false
				m.CopyFileModalView.Input = ""
			}
			return m, cmd

		case ViewDeleteConfirm:
			var cmd tea.Cmd
			m.DeleteConfirmModal, cmd = m.DeleteConfirmModal.Update(msg)
			if m.DeleteConfirmModal.Confirmed {
				// Delete the file
				cmd = DeleteFileCmd(m.DeleteConfirmModal.TaskName, m.DeleteConfirmModal.FileName)
				m.CurrentView = ViewSessions
				m.DeleteConfirmModal.Confirmed = false
				return m, cmd
			} else if m.DeleteConfirmModal.Cancelled {
				// Cancel and go back to sessions view
				m.CurrentView = ViewSessions
				m.DeleteConfirmModal.Cancelled = false
			}
			return m, cmd

		case ViewModal:
			var cmd tea.Cmd
			m.LaunchAgentModalView, cmd = m.LaunchAgentModalView.Update(msg)

			// Check if form was submitted
			selectedField := m.LaunchAgentModalView.getSelectedField()
			if msg.String() == "enter" && selectedField == "ok" {
				// Launch agent script in background
				err := m.LaunchAgentScript(
					m.SessionsView.SelectedTask,
					m.SessionsView.Sessions[m.SessionsView.SelectedIndex],
					m.LaunchAgentModalView.FormData.WorktreeName,
					m.LaunchAgentModalView.FormData.Mode,
					fmt.Sprintf("%s/%s", GetRepoPath(), m.LaunchAgentModalView.FormData.Repo),
					m.LaunchAgentModalView.FormData.Subagent,
				)
				if err != nil {
					fmt.Printf("Error launching agent: %v\n", err)
				} else {
					fmt.Printf("Agent launched in background with session=%s, worktree=%s, mode=%s, repo=%s, subagent=%s\n",
						m.SessionsView.Sessions[m.SessionsView.SelectedIndex],
						m.LaunchAgentModalView.FormData.WorktreeName,
						m.LaunchAgentModalView.FormData.Mode,
						m.LaunchAgentModalView.FormData.Repo,
						m.LaunchAgentModalView.FormData.Subagent)
				}
				m.CurrentView = ViewSessions
			} else if msg.String() == "enter" && selectedField == "cancel" {
				m.CurrentView = ViewSessions
			}
			return m, cmd
		}

	case EditorFinishedMsg:
		// Editor completed, just redraw
		return m, nil

	case FileCopiedMsg:
		// Copy completed, reload the sessions list
		m.SessionsView.LoadForTask(m.TasksView.Tasks[m.TasksView.SelectedIndex])
		return m, nil

	case FileDeletedMsg:
		// Delete completed, reload the sessions list
		m.SessionsView.LoadForTask(m.TasksView.Tasks[m.TasksView.SelectedIndex])
		return m, nil
	}

	return m, nil
}

func (m RootModel) View() string {
	if m.Width == 0 {
		return "Loading..."
	}

	var content string

	if m.InCommandMode {
		content = m.CommandMode.View()
	} else {
		switch m.CurrentView {
		case ViewTasks:
			content = m.TasksView.View()
		case ViewSessions:
			content = m.SessionsView.View()
		case ViewHelp:
			content = m.HelpView.View()
		case ViewCopyFileModal:
			content = m.CopyFileModalView.View()
		case ViewDeleteConfirm:
			content = m.DeleteConfirmModal.View()
		case ViewModal:
			content = m.LaunchAgentModalView.View()
		}
	}

	header := TitleStyle.Render("ORCHESTRATOR TERM")
	footer := m.renderFooter()

	height := m.Height - lipgloss.Height(header) - lipgloss.Height(footer) - 2
	contentBox := BorderStyle.Height(height).Render(content)

	return DocStyle.Render(lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		contentBox,
		footer,
	))
}

func (m RootModel) renderFooter() string {
	var status string
	if m.CurrentView == ViewSessions && len(m.SessionsView.Sessions) > 0 {
		status = fmt.Sprintf("View: %s (%s) | Selected: %d | Commands: :tasks :sessions :quit ?",
			m.CurrentView, m.SessionsView.SelectedTask, m.SessionsView.SelectedIndex)
	} else {
		status = fmt.Sprintf("View: %s | Selected: %d | Commands: :tasks :sessions :quit ?",
			m.CurrentView, m.getSelectedIndex())
	}
	return ItemStyle.Render(status)
}

func (m RootModel) getSelectedIndex() int {
	switch m.CurrentView {
	case ViewTasks:
		return m.TasksView.SelectedIndex
	case ViewSessions:
		return m.SessionsView.SelectedIndex
	case ViewModal:
		return m.LaunchAgentModalView.SelectedFieldIndex
	}
	return 0
}

func (m RootModel) processCommand(cmd string) RootModel {
	cmd = strings.ToLower(strings.TrimSpace(cmd))

	switch cmd {
	case "tasks":
		m.CurrentView = ViewTasks
		m.TasksView.LoadTasks()
	case "sessions":
		m.CurrentView = ViewSessions
	case "quit":
		os.Exit(0)
	}

	return m
}

func (m RootModel) LaunchAgentScript(task, session, worktree, mode, path, subagent string) error {
	// Extract the original repo name from the path
	// path format: /path/to/repo-name -> repo-name
	repoName := filepath.Base(path)
	
	// Build the worktree directory structure
	// <env.REPO_PATH>/worktrees/<original_repo>/<worktree>/
	repoPath := GetRepoPath()
	worktreeDir := filepath.Join(repoPath, "worktrees", repoName, worktree)
	
	// Read the session file contents for the prompt
	prompt := ReadSessionFile(task, session)

	launch_agent_command := fmt.Sprintf(
		"code chat --mode=\"%s\" \"%s\" .",
		mode, prompt,
	)


	// Build command to create git worktree and then execute the subagent script
	// First create the worktree, then run the subagent in that worktree
	cmd := exec.Command("bash", "-c", fmt.Sprintf(
		"cd %q && mkdir -p %q && git worktree add %q && cd %q && %s",
		path, worktreeDir, worktreeDir, worktreeDir, launch_agent_command,
	))

	// Run in background without waiting
	return cmd.Start()
}

func generateWorktreeName(task, session string) string {
	// Remove file extensions from task name
	task = strings.TrimSuffix(task, ".md")
	session = strings.TrimSuffix(session, ".yaml")
	// Combine task and session names with a hyphen
	return task + "-" + session
}
