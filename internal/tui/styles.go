package tui

import "github.com/charmbracelet/lipgloss"

var (
	accentColor = lipgloss.Color("#7C3AED")
	addedColor  = lipgloss.Color("#10B981")
	removedColor = lipgloss.Color("#EF4444")
	hunkColor   = lipgloss.Color("#3B82F6")
	metaColor   = lipgloss.Color("#F59E0B")
	mutedColor  = lipgloss.Color("#6B7280")
	borderColor = lipgloss.Color("#374151")
	bgColor     = lipgloss.Color("#1F2937")

	addedStyle  = lipgloss.NewStyle().Foreground(addedColor)
	removedStyle = lipgloss.NewStyle().Foreground(removedColor)
	hunkStyle   = lipgloss.NewStyle().Foreground(hunkColor)
	fileHeaderStyle = lipgloss.NewStyle().Foreground(metaColor).Bold(true)
	diffMetaStyle   = lipgloss.NewStyle().Foreground(metaColor)
	contextStyle    = lipgloss.NewStyle()

	commitBarStyle = lipgloss.NewStyle().
		Background(accentColor).
		Foreground(lipgloss.Color("#FFFFFF")).
		Padding(0, 1).
		Bold(true)

	commitDetailStyle = lipgloss.NewStyle().
		Background(accentColor).
		Foreground(lipgloss.Color("#E5E7EB"))

	statusBarStyle = lipgloss.NewStyle().
		Foreground(mutedColor).
		Padding(0, 1)

	statusKeyStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#E5E7EB")).
		Bold(true)

	panelBorderActive = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(accentColor)

	panelBorderInactive = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderColor)

	panelTitleStyle = lipgloss.NewStyle().
		Foreground(accentColor).
		Bold(true).
		Padding(0, 1)

	chatUserStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#60A5FA")).
		Bold(true)

	chatAssistantStyle = lipgloss.NewStyle().
		Foreground(addedColor).
		Bold(true)

	chatErrorStyle = lipgloss.NewStyle().
		Foreground(removedColor).
		Italic(true)

	fileListInsStyle = lipgloss.NewStyle().Foreground(addedColor)
	fileListDelStyle = lipgloss.NewStyle().Foreground(removedColor)
	fileListPathStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#E5E7EB"))
)
