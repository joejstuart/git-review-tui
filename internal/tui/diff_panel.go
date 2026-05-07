package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/jstuart/git-review-tui/internal/git"
)

type diffPanel struct {
	viewport  viewport.Model
	width     int
	height    int
	diff      git.DiffResult
	rawLines  []string
	loading   bool
	selecting bool
	selStart  int
	selEnd    int
	cursor    int
	selected  bool
}

var selectionStyle = lipgloss.NewStyle().
	Background(lipgloss.Color("#374151")).
	Foreground(lipgloss.Color("#E5E7EB"))

func newDiffPanel(width, height int) diffPanel {
	vp := viewport.New(width, height)
	return diffPanel{
		viewport: vp,
		width:    width,
		height:   height,
		loading:  true,
		selStart: -1,
		selEnd:   -1,
	}
}

func (d *diffPanel) SetSize(width, height int) {
	d.width = width
	d.height = height
	d.viewport.Width = width
	d.viewport.Height = height
}

func (d *diffPanel) SetDiff(diff git.DiffResult) {
	d.diff = diff
	d.loading = false
	d.selecting = false
	d.selected = false
	d.selStart = -1
	d.selEnd = -1
	d.cursor = 0

	d.rawLines = nil
	if len(diff.FilesChanged) > 0 {
		d.rawLines = append(d.rawLines, "  Files changed:")
		for _, f := range diff.FilesChanged {
			d.rawLines = append(d.rawLines, fmt.Sprintf("    +%d -%d  %s", f.Insertions, f.Deletions, f.Path))
		}
		d.rawLines = append(d.rawLines, "")
	}
	d.rawLines = append(d.rawLines, strings.Split(diff.RawDiff, "\n")...)

	d.viewport.SetContent(d.renderDiff())
	d.viewport.GotoTop()
}

func (d *diffPanel) SetLoading() {
	d.loading = true
	d.selecting = false
	d.selected = false
	d.selStart = -1
	d.selEnd = -1
	d.rawLines = nil
	d.viewport.SetContent("  Loading diff...")
}

func (d *diffPanel) maxLine() int {
	if len(d.rawLines) == 0 {
		return 0
	}
	return len(d.rawLines) - 1
}

func (d *diffPanel) moveCursor(delta int) {
	d.cursor += delta
	if d.cursor < 0 {
		d.cursor = 0
	}
	if d.cursor > d.maxLine() {
		d.cursor = d.maxLine()
	}
	d.ensureCursorVisible()
}

func (d *diffPanel) ensureCursorVisible() {
	if d.cursor < d.viewport.YOffset {
		d.viewport.SetYOffset(d.cursor)
	} else if d.cursor >= d.viewport.YOffset+d.viewport.Height {
		d.viewport.SetYOffset(d.cursor - d.viewport.Height + 1)
	}
}

func (d *diffPanel) ToggleSelection() {
	if d.selecting {
		d.selEnd = d.cursor
		if d.selEnd < d.selStart {
			d.selStart, d.selEnd = d.selEnd, d.selStart
		}
		d.selecting = false
		d.selected = true
		d.viewport.SetContent(d.renderDiff())
	} else {
		d.cursor = d.viewport.YOffset
		d.selStart = d.cursor
		d.selEnd = d.cursor
		d.selecting = true
		d.selected = false
		d.viewport.SetContent(d.renderDiff())
	}
}

func (d *diffPanel) ClearSelection() {
	d.selecting = false
	d.selected = false
	d.selStart = -1
	d.selEnd = -1
	d.viewport.SetContent(d.renderDiff())
}

func (d *diffPanel) SelectedText() string {
	if !d.selected || d.selStart < 0 {
		return ""
	}
	start := d.selStart
	end := d.selEnd
	if start > end {
		start, end = end, start
	}
	if start >= len(d.rawLines) {
		return ""
	}
	if end >= len(d.rawLines) {
		end = len(d.rawLines) - 1
	}
	return strings.Join(d.rawLines[start:end+1], "\n")
}

func (d *diffPanel) HasSelection() bool {
	return d.selected && d.selStart >= 0
}

func (d diffPanel) Update(msg tea.Msg) (diffPanel, tea.Cmd) {
	if d.selecting {
		if km, ok := msg.(tea.KeyMsg); ok {
			switch km.String() {
			case "up", "k":
				d.moveCursor(-1)
				d.selEnd = d.cursor
				d.viewport.SetContent(d.renderDiff())
				return d, nil
			case "down", "j":
				d.moveCursor(1)
				d.selEnd = d.cursor
				d.viewport.SetContent(d.renderDiff())
				return d, nil
			case "pgup":
				d.moveCursor(-d.viewport.Height)
				d.selEnd = d.cursor
				d.viewport.SetContent(d.renderDiff())
				return d, nil
			case "pgdown":
				d.moveCursor(d.viewport.Height)
				d.selEnd = d.cursor
				d.viewport.SetContent(d.renderDiff())
				return d, nil
			}
		}
		return d, nil
	}
	var cmd tea.Cmd
	d.viewport, cmd = d.viewport.Update(msg)
	return d, cmd
}

func (d diffPanel) View() string {
	return d.viewport.View()
}

func (d diffPanel) renderDiff() string {
	var b strings.Builder

	lo, hi := d.selStart, d.selEnd
	if lo > hi {
		lo, hi = hi, lo
	}
	showSel := d.selecting || d.selected

	for i, line := range d.rawLines {
		if showSel && lo >= 0 && i >= lo && i <= hi {
			b.WriteString(selectionStyle.Render(line))
		} else {
			b.WriteString(colorDiffLine(line))
		}
		b.WriteString("\n")
	}

	return b.String()
}

func colorDiffLine(line string) string {
	switch {
	case strings.HasPrefix(line, "diff --git"):
		return fileHeaderStyle.Render(line)
	case strings.HasPrefix(line, "+++"), strings.HasPrefix(line, "---"):
		return diffMetaStyle.Render(line)
	case strings.HasPrefix(line, "+"):
		return addedStyle.Render(line)
	case strings.HasPrefix(line, "-"):
		return removedStyle.Render(line)
	case strings.HasPrefix(line, "@@"):
		return hunkStyle.Render(line)
	default:
		return contextStyle.Render(line)
	}
}
