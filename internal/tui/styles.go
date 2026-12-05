package tui

import "github.com/charmbracelet/lipgloss"

type styles struct {
	title     lipgloss.Style
	subtitle  lipgloss.Style
	muted     lipgloss.Style
	text      lipgloss.Style
	accent    lipgloss.Style
	success   lipgloss.Style
	danger    lipgloss.Style
	warning   lipgloss.Style
	label     lipgloss.Style
	section   lipgloss.Style
	panel     lipgloss.Style
	box       lipgloss.Style
	tab       lipgloss.Style
	tabActive lipgloss.Style
	sidebar   lipgloss.Style
	selected  lipgloss.Style
	footerKey lipgloss.Style
	footer    lipgloss.Style
	banner    lipgloss.Style
	bar       lipgloss.Style
	barEmpty  lipgloss.Style
	helpKey   lipgloss.Style
	helpDesc  lipgloss.Style
}

// newStyles builds the immutable style sheet. Plain mode emits no ANSI at all
// so --snapshot stays greppable and pipe-friendly.
func newStyles(plain bool) styles {
	if plain {
		return styles{
			label:   lipgloss.NewStyle().Width(11),
			helpKey: lipgloss.NewStyle().Width(18),
			panel: lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				Padding(0, 1),
			box: lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				Padding(1, 2),
		}
	}

	accent := lipgloss.Color("#8B7BFF")
	cyan := lipgloss.Color("#5EEAD4")
	text := lipgloss.Color("#E5E7EB")
	muted := lipgloss.Color("#8B93A7")
	border := lipgloss.Color("#3B4252")
	selected := lipgloss.Color("#312E81")

	return styles{
		title:    lipgloss.NewStyle().Bold(true).Foreground(accent),
		subtitle: lipgloss.NewStyle().Foreground(muted),
		muted:    lipgloss.NewStyle().Foreground(muted),
		text:     lipgloss.NewStyle().Foreground(text),
		accent:   lipgloss.NewStyle().Foreground(accent),
		success:  lipgloss.NewStyle().Foreground(lipgloss.Color("#34D399")),
		danger:   lipgloss.NewStyle().Foreground(lipgloss.Color("#F87171")),
		warning:  lipgloss.NewStyle().Foreground(lipgloss.Color("#FBBF24")),
		label:    lipgloss.NewStyle().Foreground(muted).Width(11),
		section:  lipgloss.NewStyle().Bold(true).Foreground(cyan),
		panel: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(border).
			Padding(0, 1),
		box: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(accent).
			Padding(1, 2),
		tab:       lipgloss.NewStyle().Foreground(muted).Padding(0, 1),
		tabActive: lipgloss.NewStyle().Bold(true).Foreground(text).Background(selected).Padding(0, 1),
		sidebar:   lipgloss.NewStyle().Bold(true).Foreground(muted),
		selected:  lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFFFFF")).Background(selected),
		footerKey: lipgloss.NewStyle().Bold(true).Foreground(cyan),
		footer:    lipgloss.NewStyle().Foreground(muted),
		banner:    lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FCA5A5")).Background(lipgloss.Color("#4C1D1D")),
		bar:       lipgloss.NewStyle().Foreground(cyan),
		barEmpty:  lipgloss.NewStyle().Foreground(border),
		helpKey:   lipgloss.NewStyle().Bold(true).Foreground(cyan).Width(18),
		helpDesc:  lipgloss.NewStyle().Foreground(text),
	}
}
