package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/jstuart/git-review-tui/internal/git"
	"github.com/jstuart/git-review-tui/internal/ollama"
	"github.com/jstuart/git-review-tui/internal/tui"
)

func main() {
	repo := flag.String("repo", ".", "path to git repository")
	base := flag.String("base", "main", "base branch to compare against")
	model := flag.String("model", "gemma4:latest", "ollama model name")
	ollamaURL := flag.String("ollama-url", "http://localhost:11434", "ollama API base URL")
	flag.Parse()

	repoPath, err := filepath.Abs(*repo)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error resolving repo path: %v\n", err)
		os.Exit(1)
	}

	branch, err := git.GetCurrentBranch(repoPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting current branch: %v\n", err)
		os.Exit(1)
	}

	commits, err := git.GetBranchCommits(repoPath, *base)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting commits: %v\n", err)
		os.Exit(1)
	}

	if len(commits) == 0 {
		fmt.Fprintf(os.Stderr, "No commits found on branch %q since diverging from %q\n", branch, *base)
		os.Exit(0)
	}

	fmt.Fprintf(os.Stderr, "Found %d commits on branch %q\n", len(commits), branch)

	client := ollama.NewClient(*ollamaURL, *model)
	m := tui.NewModel(commits, client, repoPath, branch)

	p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
