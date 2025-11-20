package models

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

func LoadFilesFromDirectory(dir string) []string {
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

func LoadSessionsForTask(taskName string) []string {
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

func LoadRepositories() []string {
	var repos []string

	repoPath := GetRepoPath()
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

func GetRepoPath() string {
	return os.Getenv("REPO_PATH")
}

func EditFileCmd(taskName, fileName string) tea.Cmd {
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "vim"
	}

	// Build the full path to the file
	taskDir := strings.TrimSuffix(taskName, ".md")
	filePath := filepath.Join("./sessions", taskDir, fileName)

	c := exec.Command(editor, filePath)
	return tea.ExecProcess(c, func(err error) tea.Msg {
		return EditorFinishedMsg{Err: err}
	})
}
