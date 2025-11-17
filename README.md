# Orchestrator Term

A terminal UI (TUI) application written in Go for managing tasks and sessions.

## Features

- **`:tasks` command** - Display all files in the tasks folder
- **`:sessions` command** - Display all files in the sessions folder
- Command mode (press `:` to enter)
- Keyboard navigation (j/k or arrow keys)
- Help view (press `?`)

## Prerequisites

- Go 1.23 or higher

## Building

```bash
make build
```

## Running

```bash
./orchestrator-term
```

## Quick Start

First, ensure Go is in your PATH:

```bash
export PATH=/usr/local/go/bin:$PATH
```

Then build and run the app using make:

```bash
make build    # Build the application
make run      # Build and run
```

Further tune your experience using ENV variables:
```bash
export REPO_PATH=/path/to/git/repos/
./orchestrator-term
```

## Usage

### Keyboard Shortcuts

| Shortcut | Action |
|----------|--------|
| `:` | Enter command mode |
| `?` | Show help |
| `q` | Quit |
| `j` / `↓` | Move down |
| `k` / `↑` | Move up |
| `enter` | Execute command (in command mode) |
| `esc` | Exit command mode |

### Commands

| Command | Action |
|---------|--------|
| `:tasks` | Show tasks view |
| `:sessions` | Show sessions view |
| `:quit` | Exit the application |
