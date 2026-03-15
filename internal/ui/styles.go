package ui

import "github.com/charmbracelet/lipgloss"

var (
	// Colors
	accentColor      = lipgloss.Color("86")  // Cyan
	mutedColor       = lipgloss.Color("245") // Gray
	backgroundColor  = lipgloss.Color("black")
	starColor        = lipgloss.Color("228") // Yellow for stars

	// Styles
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(accentColor).
			MarginBottom(1)

	bioStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("white"))

	navStyle = lipgloss.NewStyle().
			Padding(0, 2)

	navSelectedStyle = lipgloss.NewStyle().
				Padding(0, 2).
				Foreground(backgroundColor).
				Background(accentColor).
				Bold(true)

	footerStyle = lipgloss.NewStyle().
			Foreground(mutedColor).
			MarginTop(1)

	sectionTitleStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(accentColor).
				MarginBottom(1)

	itemStyle = lipgloss.NewStyle().
			MarginBottom(1)

	itemTitleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("white")).
			Bold(true)

	itemDescStyle = lipgloss.NewStyle().
			Foreground(mutedColor)
)
