package tui

import "github.com/jstuart/git-review-tui/internal/git"

type diffLoadedMsg struct {
	diff git.DiffResult
	err  error
}

type chatTokenMsg struct {
	token string
}

type chatDoneMsg struct{}

type chatErrorMsg struct {
	err error
}
