package ui

import "github.com/charmbracelet/lipgloss"

var (
	accentColor = lipgloss.Color("208") // Orange for stars/accents
	greenColor  = lipgloss.Color("48")  // Bright green for the name
	mutedColor  = lipgloss.Color("245") // Gray

	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(greenColor)

	bioStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("252"))

	navStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("252")).
			PaddingRight(4)

	navSelectedStyle = lipgloss.NewStyle().
				Foreground(accentColor).
				Bold(true).
				PaddingRight(4)

	navMarkerStyle = lipgloss.NewStyle().
			Foreground(accentColor).
			Bold(true)

	footerStyle = lipgloss.NewStyle().
			Foreground(mutedColor)

	sectionTitleStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(greenColor).
				MarginBottom(1)

	// Orange subheadings (Creations project titles, Contacts platform labels)
	subheadingStyle = lipgloss.NewStyle().
			Foreground(accentColor).
			Bold(true)

	itemTitleStyle = subheadingStyle

	itemDescStyle = lipgloss.NewStyle().
			Foreground(mutedColor)

	// About tab body (bright white, not gray)
	aboutBodyStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("15"))
)
