package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/jstuart/git-review-tui/internal/git"
	"github.com/jstuart/git-review-tui/internal/ollama"
)

type pane int

const (
	diffPane pane = iota
	chatPane
)

type Model struct {
	commits      []git.CommitInfo
	currentIndex int

	diffPanel diffPanel
	chatPanel chatPanel

	chatVisible bool
	focused     pane
	width       int
	height      int

	ollamaClient *ollama.Client
	repoPath     string
	branch       string

	chatHistory map[string]chatState

	tokenCh <-chan string
	errCh   <-chan error

	searching    bool
	searchQuery  string
	searchMatch  int
}

type chatState struct {
	messages []ollama.Message
	history  string
}

func NewModel(commits []git.CommitInfo, client *ollama.Client, repoPath, branch string) Model {
	return Model{
		commits:      commits,
		ollamaClient: client,
		repoPath:     repoPath,
		branch:       branch,
		chatVisible:  true,
		focused:      diffPane,
		chatHistory:  make(map[string]chatState),
		diffPanel:    newDiffPanel(80, 24),
		chatPanel:    newChatPanel(40, 24, client),
	}
}

func (m Model) Init() tea.Cmd {
	return m.loadDiff(0)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.resizePanels()
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)

	case tea.MouseMsg:
		if m.focused == chatPane {
			cp, cmd := m.chatPanel.Update(msg)
			m.chatPanel = cp
			return m, cmd
		}
		dp, cmd := m.diffPanel.Update(msg)
		m.diffPanel = dp
		return m, cmd

	case diffLoadedMsg:
		if msg.err != nil {
			return m, nil
		}
		m.diffPanel.SetDiff(msg.diff)
		m.chatPanel.SetCommitContext(m.commits[m.currentIndex], msg.diff)
		if state, ok := m.chatHistory[m.commits[m.currentIndex].Hash]; ok {
			m.chatPanel.messages = state.messages
			m.chatPanel.history = state.history
			m.chatPanel.updateViewport()
		}
		return m, nil

	case chatTokenMsg:
		m.chatPanel.appendToken(msg.token)
		return m, waitForToken(m.tokenCh, m.errCh)

	case chatDoneMsg:
		m.chatPanel.streaming = false
		m.tokenCh = nil
		m.errCh = nil
		hash := m.commits[m.currentIndex].Hash
		m.chatPanel.messages = append(m.chatPanel.messages, ollama.Message{
			Role:    "assistant",
			Content: m.chatPanel.currentContent,
		})
		m.chatPanel.currentContent = ""
		m.chatPanel.history += "\n\n"
		m.chatPanel.updateViewport()
		m.chatHistory[hash] = chatState{
			messages: m.chatPanel.messages,
			history:  m.chatPanel.history,
		}
		return m, nil

	case chatErrorMsg:
		var cp chatPanel
		cp, _ = m.chatPanel.Update(msg)
		m.chatPanel = cp
		m.tokenCh = nil
		m.errCh = nil
		return m, nil
	}

	return m, nil
}

func (m Model) View() string {
	if m.width == 0 {
		return "Loading..."
	}

	commitBar := m.renderCommitBar()
	statusBar := m.renderStatusBar()
	contentHeight := m.height - lipgloss.Height(commitBar) - lipgloss.Height(statusBar)
	if contentHeight < 1 {
		contentHeight = 1
	}

	var content string
	if m.chatVisible {
		diffWidth := m.width*65/100 - 2
		chatWidth := m.width - diffWidth - 4
		if chatWidth < 20 {
			chatWidth = 20
			diffWidth = m.width - chatWidth - 4
		}
		panelHeight := contentHeight - 2

		m.diffPanel.SetSize(diffWidth, panelHeight)
		m.chatPanel.SetSize(chatWidth, panelHeight)

		diffBorder := panelBorderInactive
		chatBorder := panelBorderInactive
		if m.focused == diffPane {
			diffBorder = panelBorderActive
		} else {
			chatBorder = panelBorderActive
		}

		diffBox := diffBorder.
			Width(diffWidth).
			Height(panelHeight).
			Render(m.diffPanel.View())

		chatBox := chatBorder.
			Width(chatWidth).
			Height(panelHeight).
			Render(m.chatPanel.View())

		content = lipgloss.JoinHorizontal(lipgloss.Top, diffBox, chatBox)
	} else {
		panelWidth := m.width - 2
		panelHeight := contentHeight - 2

		m.diffPanel.SetSize(panelWidth, panelHeight)

		diffBorder := panelBorderActive
		content = diffBorder.
			Width(panelWidth).
			Height(panelHeight).
			Render(m.diffPanel.View())
	}

	return lipgloss.JoinVertical(lipgloss.Left, commitBar, content, statusBar)
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.searching {
		return m.handleSearchKey(msg)
	}

	if m.focused == chatPane && m.chatPanel.input.Focused() {
		if key.Matches(msg, keys.FocusDiff) {
			m.focused = diffPane
			m.chatPanel.Blur()
			return m, nil
		}
		if key.Matches(msg, keys.Send) {
			text := strings.TrimSpace(m.chatPanel.input.Value())
			if text != "" && !m.chatPanel.streaming {
				m.chatPanel.input.Reset()
				cmd, tokenCh, errCh := m.chatPanel.sendMessage(text)
				m.tokenCh = tokenCh
				m.errCh = errCh
				return m, cmd
			}
			return m, nil
		}
		var cmd tea.Cmd
		cp, c := m.chatPanel.Update(msg)
		m.chatPanel = cp
		cmd = c
		return m, cmd
	}

	if m.diffPanel.selecting {
		switch {
		case key.Matches(msg, keys.Select):
			m.diffPanel.ToggleSelection()
			return m, nil
		case key.Matches(msg, keys.FocusDiff):
			m.diffPanel.ClearSelection()
			return m, nil
		}
		dp, cmd := m.diffPanel.Update(msg)
		m.diffPanel = dp
		return m, cmd
	}

	switch {
	case key.Matches(msg, keys.Quit):
		return m, tea.Quit
	case key.Matches(msg, keys.Search):
		m.searching = true
		m.searchQuery = ""
		m.searchMatch = -1
		return m, nil
	case key.Matches(msg, keys.Select):
		m.diffPanel.ToggleSelection()
		return m, nil
	case key.Matches(msg, keys.NextCommit):
		return m.navigateCommit(1)
	case key.Matches(msg, keys.PrevCommit):
		return m.navigateCommit(-1)
	case key.Matches(msg, keys.ToggleChat):
		m.chatVisible = !m.chatVisible
		if !m.chatVisible {
			m.focused = diffPane
			m.chatPanel.Blur()
		}
		return m, nil
	case key.Matches(msg, keys.FocusChat):
		if m.diffPanel.HasSelection() {
			m.chatPanel.selectedCode = m.diffPanel.SelectedText()
			m.diffPanel.ClearSelection()
		}
		if !m.chatVisible {
			m.chatVisible = true
		}
		m.focused = chatPane
		m.chatPanel.Focus()
		return m, nil
	}

	dp, cmd := m.diffPanel.Update(msg)
	m.diffPanel = dp
	return m, cmd
}

func (m Model) handleSearchKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.searching = false
		m.searchQuery = ""
		m.searchMatch = -1
		return m, nil
	case "enter":
		if m.searchMatch >= 0 && m.searchMatch != m.currentIndex {
			m.searching = false
			idx := m.searchMatch
			m.searchQuery = ""
			m.searchMatch = -1
			return m.navigateTo(idx)
		}
		m.searching = false
		m.searchQuery = ""
		m.searchMatch = -1
		return m, nil
	case "backspace":
		if len(m.searchQuery) > 0 {
			m.searchQuery = m.searchQuery[:len(m.searchQuery)-1]
			m.searchMatch = m.findMatch(m.searchQuery)
		}
		return m, nil
	case "up", "left":
		m.searchMatch = m.findMatchFrom(m.searchQuery, m.searchMatch, -1)
		return m, nil
	case "down", "right":
		m.searchMatch = m.findMatchFrom(m.searchQuery, m.searchMatch, 1)
		return m, nil
	default:
		if len(msg.String()) == 1 {
			m.searchQuery += msg.String()
			m.searchMatch = m.findMatch(m.searchQuery)
		}
		return m, nil
	}
}

func (m Model) findMatch(query string) int {
	if query == "" {
		return -1
	}
	q := strings.ToLower(query)
	for i, c := range m.commits {
		subj := strings.ToLower(c.Subject)
		hash := strings.ToLower(c.ShortHash)
		if strings.Contains(subj, q) || strings.Contains(hash, q) {
			return i
		}
	}
	return -1
}

func (m Model) findMatchFrom(query string, current, direction int) int {
	if query == "" {
		return -1
	}
	q := strings.ToLower(query)
	n := len(m.commits)
	start := current + direction
	for i := 0; i < n; i++ {
		idx := ((start + i*direction) % n + n) % n
		c := m.commits[idx]
		subj := strings.ToLower(c.Subject)
		hash := strings.ToLower(c.ShortHash)
		if strings.Contains(subj, q) || strings.Contains(hash, q) {
			return idx
		}
	}
	return current
}

func (m Model) navigateTo(index int) (tea.Model, tea.Cmd) {
	if index < 0 || index >= len(m.commits) || index == m.currentIndex {
		return m, nil
	}
	if m.chatPanel.streaming {
		m.chatPanel.CancelStream()
	}
	hash := m.commits[m.currentIndex].Hash
	m.chatHistory[hash] = chatState{
		messages: m.chatPanel.messages,
		history:  m.chatPanel.history,
	}
	m.currentIndex = index
	m.diffPanel.SetLoading()
	return m, m.loadDiff(index)
}

func (m Model) navigateCommit(delta int) (tea.Model, tea.Cmd) {
	next := m.currentIndex + delta
	if next < 0 || next >= len(m.commits) {
		return m, nil
	}

	if m.chatPanel.streaming {
		m.chatPanel.CancelStream()
	}
	hash := m.commits[m.currentIndex].Hash
	m.chatHistory[hash] = chatState{
		messages: m.chatPanel.messages,
		history:  m.chatPanel.history,
	}

	m.currentIndex = next
	m.diffPanel.SetLoading()
	return m, m.loadDiff(next)
}

func (m Model) loadDiff(index int) tea.Cmd {
	commit := m.commits[index]
	repoPath := m.repoPath
	return func() tea.Msg {
		diff, err := git.GetCommitDiff(repoPath, commit.Hash)
		return diffLoadedMsg{diff: diff, err: err}
	}
}

func (m Model) renderCommitBar() string {
	if len(m.commits) == 0 {
		return ""
	}
	c := m.commits[m.currentIndex]
	nav := fmt.Sprintf(" %d/%d ", m.currentIndex+1, len(m.commits))
	info := fmt.Sprintf(" %s  %s  %s  %s ", c.ShortHash, c.Subject, c.Author, c.Date.Format("2006-01-02"))

	navPart := commitBarStyle.Render(nav)
	infoPart := commitDetailStyle.
		Width(m.width - lipgloss.Width(navPart)).
		Render(info)

	return lipgloss.JoinHorizontal(lipgloss.Left, navPart, infoPart)
}

func (m Model) renderStatusBar() string {
	if m.searching {
		prompt := statusKeyStyle.Render("Search: ") + m.searchQuery + "▋"
		if m.searchMatch >= 0 {
			c := m.commits[m.searchMatch]
			match := fmt.Sprintf("  → %d/%d %s %s", m.searchMatch+1, len(m.commits), c.ShortHash, c.Subject)
			prompt += lipgloss.NewStyle().Foreground(addedColor).Render(match)
		} else if m.searchQuery != "" {
			prompt += lipgloss.NewStyle().Foreground(removedColor).Render("  no match")
		}
		hint := "   " + statusKeyStyle.Render("enter") + " go  " + statusKeyStyle.Render("↑/↓") + " next/prev  " + statusKeyStyle.Render("esc") + " cancel"
		return statusBarStyle.Width(m.width).Render(prompt + hint)
	}

	var parts []string
	add := func(k, desc string) {
		parts = append(parts, statusKeyStyle.Render(k)+" "+desc)
	}

	if m.diffPanel.selecting {
		add("↑/↓", "extend selection")
		add("v", "finish selection")
		add("esc", "cancel")
	} else if m.diffPanel.HasSelection() {
		add("/", "ask about selection")
		add("v", "reselect")
		add("esc", "clear")
		add("←/→", "navigate")
	} else if m.focused == chatPane {
		add("↑/↓", "scroll chat")
		add("enter", "send")
		add("esc", "back to diff")
	} else {
		add("←/→", "navigate")
		add("↑/↓", "scroll")
		add("v", "select code")
		add("?", "search")
		add("tab", "toggle chat")
		add("/", "chat")
		add("q", "quit")
	}

	return statusBarStyle.Width(m.width).Render(strings.Join(parts, "   "))
}

func (m Model) resizePanels() {
	contentHeight := m.height - 2
	if contentHeight < 1 {
		contentHeight = 1
	}
	if m.chatVisible {
		diffWidth := m.width*65/100 - 2
		chatWidth := m.width - diffWidth - 4
		m.diffPanel.SetSize(diffWidth, contentHeight-2)
		m.chatPanel.SetSize(chatWidth, contentHeight-2)
	} else {
		m.diffPanel.SetSize(m.width-2, contentHeight-2)
	}
}

