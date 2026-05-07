package tui

import (
	"context"
	"fmt"
	"strings"
	"unicode"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/jstuart/git-review-tui/internal/git"
	"github.com/jstuart/git-review-tui/internal/ollama"
)

type chatPanel struct {
	viewport       viewport.Model
	input          textarea.Model
	messages       []ollama.Message
	history        string
	currentContent string
	selectedCode   string
	width          int
	height         int
	streaming      bool
	client         *ollama.Client
	cancel         context.CancelFunc
	commitCtx      chatContext
	available      bool
}

type chatContext struct {
	commit git.CommitInfo
	diff   git.DiffResult
}

func newChatPanel(width, height int, client *ollama.Client) chatPanel {
	ta := textarea.New()
	ta.Placeholder = "Ask about this commit..."
	ta.ShowLineNumbers = false
	ta.SetHeight(3)
	ta.SetWidth(width)
	ta.CharLimit = 2000

	vpHeight := height - 5
	if vpHeight < 1 {
		vpHeight = 1
	}
	vp := viewport.New(width, vpHeight)

	available := true
	if client != nil {
		if err := client.Ping(); err != nil {
			available = false
		}
	} else {
		available = false
	}

	return chatPanel{
		viewport:  vp,
		input:     ta,
		width:     width,
		height:    height,
		client:    client,
		available: available,
	}
}

func (c *chatPanel) SetSize(width, height int) {
	c.width = width
	c.height = height
	vpHeight := height - 5
	if vpHeight < 1 {
		vpHeight = 1
	}
	c.viewport.Width = width
	c.viewport.Height = vpHeight
	c.input.SetWidth(width)
}

func (c *chatPanel) SetCommitContext(commit git.CommitInfo, diff git.DiffResult) {
	c.commitCtx = chatContext{commit: commit, diff: diff}
	c.messages = nil
	c.history = ""
	c.currentContent = ""
	c.streaming = false
	c.viewport.SetContent("")
	if c.cancel != nil {
		c.cancel()
		c.cancel = nil
	}
}

func (c *chatPanel) Focus() {
	c.input.Focus()
}

func (c *chatPanel) Blur() {
	c.input.Blur()
}

func (c chatPanel) Update(msg tea.Msg) (chatPanel, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		if c.input.Focused() {
			switch msg.String() {
			case "enter":
				return c, nil
			case "up", "down", "pgup", "pgdown", "home", "end":
				var cmd tea.Cmd
				c.viewport, cmd = c.viewport.Update(msg)
				cmds = append(cmds, cmd)
				return c, tea.Batch(cmds...)
			default:
				var cmd tea.Cmd
				c.input, cmd = c.input.Update(msg)
				cmds = append(cmds, cmd)
			}
		}
	case chatTokenMsg:
		c.appendToken(msg.token)
	case chatDoneMsg:
		c.streaming = false
	case chatErrorMsg:
		c.streaming = false
		c.history += "\n" + chatErrorStyle.Render(fmt.Sprintf("Error: %v", msg.err)) + "\n"
		c.updateViewport()
	default:
		var cmd tea.Cmd
		c.viewport, cmd = c.viewport.Update(msg)
		cmds = append(cmds, cmd)
	}

	return c, tea.Batch(cmds...)
}

func (c chatPanel) View() string {
	if !c.available {
		msg := chatErrorStyle.Render("  Ollama not available.\n  Start ollama to enable chat.")
		return msg + "\n\n" + c.input.View()
	}
	return c.viewport.View() + "\n" + c.input.View()
}

func (c *chatPanel) sendMessage(text string) (tea.Cmd, <-chan string, <-chan error) {
	displayText := text
	if c.selectedCode != "" {
		displayText = text + "\n" + lipgloss.NewStyle().Foreground(mutedColor).Italic(true).Render("[with selected code]")
	}
	c.history += chatUserStyle.Render("You: ") + displayText + "\n\n"
	c.history += chatAssistantStyle.Render("AI: ")
	c.updateViewport()

	msgContent := text
	if c.selectedCode != "" {
		msgContent = text + "\n\nThe user has selected the following code from the diff:\n```\n" + c.selectedCode + "\n```"
		c.selectedCode = ""
	}
	c.messages = append(c.messages, ollama.Message{Role: "user", Content: msgContent})
	c.streaming = true
	c.currentContent = ""

	systemPrompt := buildSystemPrompt(c.commitCtx.commit, c.commitCtx.diff)

	allMessages := []ollama.Message{
		{Role: "system", Content: systemPrompt},
	}
	allMessages = append(allMessages, c.messages...)

	ctx, cancel := context.WithCancel(context.Background())
	c.cancel = cancel

	tokenCh, errCh := c.client.ChatStream(ctx, allMessages)

	return waitForToken(tokenCh, errCh), tokenCh, errCh
}

func (c *chatPanel) appendToken(token string) {
	c.history += token
	c.currentContent += token
	c.updateViewport()
}

func (c *chatPanel) updateViewport() {
	c.viewport.SetContent(wordWrap(c.history, c.width))
	c.viewport.GotoBottom()
}

func wordWrap(text string, width int) string {
	if width <= 0 {
		return text
	}
	var result strings.Builder
	for _, line := range strings.Split(text, "\n") {
		if lineLen(line) <= width {
			result.WriteString(line)
			result.WriteByte('\n')
			continue
		}
		remaining := line
		for lineLen(remaining) > width {
			cut := findWrapPoint(remaining, width)
			result.WriteString(remaining[:cut])
			result.WriteByte('\n')
			remaining = strings.TrimLeftFunc(remaining[cut:], unicode.IsSpace)
		}
		if remaining != "" {
			result.WriteString(remaining)
			result.WriteByte('\n')
		}
	}
	return strings.TrimRight(result.String(), "\n")
}

func lineLen(s string) int {
	n := 0
	inEscape := false
	for _, r := range s {
		if r == '\x1b' {
			inEscape = true
			continue
		}
		if inEscape {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
				inEscape = false
			}
			continue
		}
		n++
	}
	return n
}

func findWrapPoint(s string, width int) int {
	visible := 0
	lastSpace := -1
	inEscape := false
	for i, r := range s {
		if r == '\x1b' {
			inEscape = true
			continue
		}
		if inEscape {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
				inEscape = false
			}
			continue
		}
		if unicode.IsSpace(r) {
			lastSpace = i
		}
		visible++
		if visible >= width {
			if lastSpace > 0 {
				return lastSpace
			}
			return i
		}
	}
	return len(s)
}

func (c *chatPanel) CancelStream() {
	if c.cancel != nil {
		c.cancel()
		c.cancel = nil
		c.streaming = false
	}
}

func waitForToken(tokenCh <-chan string, errCh <-chan error) tea.Cmd {
	return func() tea.Msg {
		select {
		case token, ok := <-tokenCh:
			if !ok {
				return chatDoneMsg{}
			}
			return chatTokenMsg{token: token}
		case err, ok := <-errCh:
			if !ok {
				return chatDoneMsg{}
			}
			if err != nil {
				return chatErrorMsg{err: err}
			}
			return chatDoneMsg{}
		}
	}
}

func buildSystemPrompt(commit git.CommitInfo, diff git.DiffResult) string {
	var b strings.Builder
	b.WriteString(`You are a code review assistant helping a developer understand a git commit.
You have the full diff and metadata for this commit below.

When answering:
- Be concise and direct
- Reference specific files, functions, or line changes when relevant
- If asked "what does this do", summarize the intent and key changes
- If asked about potential issues, focus on bugs, edge cases, or missed error handling
- You can see the complete diff, so quote specific code when it helps

`)
	b.WriteString("## Commit metadata\n")
	b.WriteString(fmt.Sprintf("Hash: %s\n", commit.ShortHash))
	b.WriteString(fmt.Sprintf("Subject: %s\n", commit.Subject))
	b.WriteString(fmt.Sprintf("Author: %s\n", commit.Author))
	b.WriteString(fmt.Sprintf("Date: %s\n", commit.Date.Format("2006-01-02 15:04")))
	if commit.Body != "" {
		b.WriteString(fmt.Sprintf("Body:\n%s\n", commit.Body))
	}
	b.WriteString("\n## Changed files\n")
	for _, f := range diff.FilesChanged {
		b.WriteString(fmt.Sprintf("- %s (+%d, -%d)\n", f.Path, f.Insertions, f.Deletions))
	}

	rawDiff := diff.RawDiff
	if len(rawDiff) > 30000 {
		rawDiff = rawDiff[:30000] + "\n... (diff truncated)"
	}
	b.WriteString("\n## Full diff\n```diff\n")
	b.WriteString(rawDiff)
	b.WriteString("\n```\n")

	return b.String()
}
