package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	viewTasks    = "tasks"
	viewSessions = "sessions"
	viewHelp     = "help"
	viewModal    = "modal"
)

type editorFinishedMsg struct {
	err error
}

var (
	docStyle    = lipgloss.NewStyle().Padding(1, 2)
	titleStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212")).Padding(0, 1)
	borderStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(1).BorderForeground(lipgloss.Color("212"))
	itemStyle   = lipgloss.NewStyle().Padding(0, 2)
	selectedStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("212")).
		Bold(true).
		Padding(0, 1).
		MarginLeft(1)
	modalStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("205")).
		Padding(1, 2).
		MarginTop(2).
		MarginLeft(4).
		Width(60)
)

type model struct {
	currentView   string
	tasks         []string
	sessions      []string
	selected      int
	selectedTask  string
	selectedFile  string
	commandBuffer string
	inCommandMode bool
	width         int
	height        int
	repos         []string
	modalTitle    string
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case editorFinishedMsg:
		// Editor has completed, just redraw
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			if m.inCommandMode {
				m.inCommandMode = false
				m.commandBuffer = ""
				return m, nil
			}
			if m.currentView == viewModal {
				m.currentView = viewSessions
				return m, nil
			}
			return m, tea.Quit

		case ":":
			if m.currentView != viewModal {
				m.inCommandMode = true
				m.commandBuffer = ""
			}
			return m, nil

		case "enter":
			if m.inCommandMode {
				m = m.processCommand(m.commandBuffer)
				m.inCommandMode = false
				m.commandBuffer = ""
				m.selected = 0
				return m, nil
			}
			// Handle enter in tasks view to navigate to sessions
			if m.currentView == viewTasks && len(m.tasks) > 0 {
				m.selectedTask = m.tasks[m.selected]
				m.currentView = viewSessions
				m.sessions = loadSessionsForTask(m.selectedTask)
				m.selected = 0
				return m, nil
			}
			// Handle enter in sessions view to open modal for agent launch
			if m.currentView == viewSessions && len(m.sessions) > 0 {
				m.selectedFile = m.sessions[m.selected]
				m.repos = loadRepositories()
				m.currentView = viewModal
				m.selected = 0
				m.modalTitle = fmt.Sprintf("Launch Agent for %s", m.selectedFile)
				return m, nil
			}
			// Handle enter in modal to select repo and close modal
			if m.currentView == viewModal && len(m.repos) > 0 {
				selectedRepo := m.repos[m.selected]
				fmt.Printf("Launching agent with session=%s and repo=%s\n", m.selectedFile, selectedRepo)
				// TODO: Actually launch the agent
				m.currentView = viewSessions
				m.selected = 0
				return m, nil
			}

		case "e":
			// Edit file in current view (sessions)
			if m.currentView == viewSessions && len(m.sessions) > 0 {
				m.selectedFile = m.sessions[m.selected]
				return m, editFileCmd(m.selectedTask, m.selectedFile)
			}

		case "backspace":
			if m.inCommandMode && len(m.commandBuffer) > 0 {
				m.commandBuffer = m.commandBuffer[:len(m.commandBuffer)-1]
				return m, nil
			}

		case "escape":
			if m.inCommandMode {
				m.inCommandMode = false
				m.commandBuffer = ""
				return m, nil
			}
			if m.currentView == viewModal {
				m.currentView = viewSessions
				return m, nil
			}

		case "up", "k":
			if !m.inCommandMode && m.selected > 0 {
				m.selected--
			}

		case "down", "j":
			if !m.inCommandMode {
				maxSelection := m.getMaxSelection()
				if m.selected < maxSelection-1 {
					m.selected++
				}
			}

		case "?":
			if !m.inCommandMode && m.currentView != viewModal {
				m.currentView = viewHelp
				m.selected = 0
			}

		default:
			if m.inCommandMode && msg.Runes != nil && len(msg.Runes) > 0 {
				m.commandBuffer += string(msg.Runes)
			}
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}

	return m, nil
}

func (m model) View() string {
	if m.width == 0 {
		return "Loading..."
	}

	var header string
	var content string

	if m.inCommandMode {
		header = titleStyle.Render("ORCHESTRATOR TERM")
		content = m.renderCommandMode()
	} else {
		header = titleStyle.Render("ORCHESTRATOR TERM")
		switch m.currentView {
		case viewTasks:
			content = m.renderTasks()
		case viewSessions:
			content = m.renderSessions()
		case viewHelp:
			content = m.renderHelp()
		case viewModal:
			content = m.renderModal()
		}
	}

	footer := m.renderFooter()

	height := m.height - lipgloss.Height(header) - lipgloss.Height(footer) - 2
	contentBox := borderStyle.Height(height).Render(content)

	return docStyle.Render(lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		contentBox,
		footer,
	))
}

func (m model) renderTasks() string {
	if len(m.tasks) == 0 {
		return itemStyle.Render("(no tasks)")
	}

	var lines []string
	for i, task := range m.tasks {
		line := itemStyle.Render("📄 " + task)
		if i == m.selected {
			line = selectedStyle.Render("> " + task)
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

func (m model) renderSessions() string {
	if len(m.sessions) == 0 {
		return itemStyle.Render("(no sessions)")
	}

	var lines []string
	for i, session := range m.sessions {
		line := itemStyle.Render("🔗 " + session)
		if i == m.selected {
			line = selectedStyle.Render("> " + session)
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

func (m model) renderModal() string {
	if len(m.repos) == 0 {
		return modalStyle.Render("No repositories found in $REPO_PATH")
	}

	title := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205")).Render(m.modalTitle)

	var lines []string
	lines = append(lines, title)
	lines = append(lines, "")

	for i, repo := range m.repos {
		line := itemStyle.Render("📁 " + repo)
		if i == m.selected {
			line = selectedStyle.Render("> " + repo)
		}
		lines = append(lines, line)
	}

	lines = append(lines, "")
	lines = append(lines, itemStyle.Render("Press enter to select, esc to cancel"))

	return modalStyle.Render(strings.Join(lines, "\n"))
}

func (m model) renderHelp() string {
	help := `
KEYBOARD SHORTCUTS:

  :             Enter command mode
  ?             Show this help
  q             Quit

COMMANDS:

  :tasks        Show tasks view
  :sessions     Show sessions view
  :quit         Exit the application

NAVIGATION:

  j/↓           Move down
  k/↑           Move up
  enter         Execute command (in command mode)
  esc           Exit command mode
`
	return itemStyle.Render(strings.TrimSpace(help))
}

func (m model) renderCommandMode() string {
	prompt := ":" + m.commandBuffer
	return itemStyle.Render(prompt + " █")
}

func (m model) renderFooter() string {
	var status string
	if m.currentView == viewSessions && m.selectedTask != "" {
		status = fmt.Sprintf("View: %s (%s) | Selected: %d | Commands: :tasks :sessions :quit ?", m.currentView, m.selectedTask, m.selected)
	} else {
		status = fmt.Sprintf("View: %s | Selected: %d | Commands: :tasks :sessions :quit ?", m.currentView, m.selected)
	}
	return itemStyle.Render(status)
}

func (m model) processCommand(cmd string) model {
	cmd = strings.ToLower(strings.TrimSpace(cmd))

	switch cmd {
	case "tasks":
		m.currentView = viewTasks
		m.tasks = loadFilesFromDirectory("./tasks")
	case "sessions":
		m.currentView = viewSessions
		m.sessions = loadFilesFromDirectory("./sessions")
	case "quit":
		os.Exit(0)
	}

	return m
}

func (m model) getMaxSelection() int {
	switch m.currentView {
	case viewTasks:
		return len(m.tasks)
	case viewSessions:
		return len(m.sessions)
	case viewModal:
		return len(m.repos)
	case viewHelp:
		return 1
	}
	return 1
}

func loadFilesFromDirectory(dir string) []string {
	var files []string

	entries, err := os.ReadDir(dir)
	if err != nil {
		return files
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			files = append(files, entry.Name())
		}
	}

	sort.Strings(files)
	return files
}

func loadSessionsForTask(taskName string) []string {
	var files []string

	// Remove .md extension if present to get the task directory name
	taskDir := strings.TrimSuffix(taskName, ".md")
	dir := filepath.Join("./sessions", taskDir)

	entries, err := os.ReadDir(dir)
	if err != nil {
		return files
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			files = append(files, entry.Name())
		}
	}

	sort.Strings(files)
	return files
}

func loadRepositories() []string {
	var repos []string

	repoPath := os.Getenv("REPO_PATH")
	if repoPath == "" {
		return repos
	}

	entries, err := os.ReadDir(repoPath)
	if err != nil {
		return repos
	}

	for _, entry := range entries {
		if entry.IsDir() {
			// Check if it's a git repository
			gitDir := filepath.Join(repoPath, entry.Name(), ".git")
			if _, err := os.Stat(gitDir); err == nil {
				repos = append(repos, entry.Name())
			}
		}
	}

	sort.Strings(repos)
	return repos
}

func editFileCmd(taskName, fileName string) tea.Cmd {
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "vim"
	}

	// Build the full path to the file
	taskDir := strings.TrimSuffix(taskName, ".md")
	filePath := filepath.Join("./sessions", taskDir, fileName)

	c := exec.Command(editor, filePath)
	return tea.ExecProcess(c, func(err error) tea.Msg {
		return editorFinishedMsg{err}
	})
}

func newModel() model {
	m := model{
		currentView: viewTasks,
		tasks:       loadFilesFromDirectory("./tasks"),
		sessions:    loadFilesFromDirectory("./sessions"),
		selected:    0,
	}
	return m
}

func main() {
	// Get the executable directory
	ex, err := os.Executable()
	if err != nil {
		panic(err)
	}
	exePath := filepath.Dir(ex)

	// Change to the executable directory
	if err := os.Chdir(exePath); err != nil {
		// If that fails, try the current directory
		if _, err := os.Stat("./tasks"); err != nil {
			fmt.Fprintf(os.Stderr, "Could not find tasks/sessions directories\n")
		}
	}

	m := newModel()
	p := tea.NewProgram(m, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
