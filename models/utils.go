package models

import (
	"io"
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

func CopyFileCmd(taskName, sourceFileName, newFileName string) tea.Cmd {
	return func() tea.Msg {
		// Build the full paths
		taskDir := strings.TrimSuffix(taskName, ".md")
		sourcePath := filepath.Join("./sessions", taskDir, sourceFileName)
		destPath := filepath.Join("./sessions", taskDir, newFileName)

		// Open source file
		src, err := os.Open(sourcePath)
		if err != nil {
			return FileCopiedMsg{SourceFile: sourceFileName, DestFile: newFileName, Err: err}
		}
		defer src.Close()

		// Create destination file
		dst, err := os.Create(destPath)
		if err != nil {
			return FileCopiedMsg{SourceFile: sourceFileName, DestFile: newFileName, Err: err}
		}
		defer dst.Close()

		// Copy file contents
		_, err = io.Copy(dst, src)
		return FileCopiedMsg{SourceFile: sourceFileName, DestFile: newFileName, Err: err}
	}
}

func DeleteFileCmd(taskName, fileName string) tea.Cmd {
	return func() tea.Msg {
		// Build the full path
		taskDir := strings.TrimSuffix(taskName, ".md")
		filePath := filepath.Join("./sessions", taskDir, fileName)

		// Delete the file
		err := os.Remove(filePath)
		return FileDeletedMsg{FileName: fileName, Err: err}
	}
}

func ReadTaskFile(taskName string) string {
	filePath := filepath.Join("./tasks", taskName)
	content, err := os.ReadFile(filePath)
	if err != nil {
		return "(error reading file)"
	}
	return string(content)
}

func ReadSessionFile(taskName, fileName string) string {
	taskDir := strings.TrimSuffix(taskName, ".md")
	filePath := filepath.Join("./sessions", taskDir, fileName)
	content, err := os.ReadFile(filePath)
	if err != nil {
		return "(error reading file)"
	}
	return string(content)
}
