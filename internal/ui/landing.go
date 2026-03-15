package ui

import (
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type navItem int

const (
	creationsNav navItem = iota
	reflectionsNav
	contactsNav
)

var navNames = []string{"Creations", "Reflections", "Contacts"}

type LandingModel struct {
	width     int
	height    int
	selected  navItem
	quitting  bool
	portrait  []string
	title     []string
	bio       []string
}

// GetSelected returns the currently selected navigation item
func (m *LandingModel) GetSelected() int {
	return int(m.selected)
}

// SetSelected sets the navigation item (for testing)
func (m *LandingModel) SetSelected(item navItem) {
	m.selected = item
}

func NewLandingModel() *LandingModel {
	// Load portrait
	portraitData, _ := os.ReadFile("assets/generated/portrait.txt")
	portrait := strings.Split(string(portraitData), "\n")

	// Load title
	titleData, _ := os.ReadFile("assets/generated/title.txt")
	title := strings.Split(string(titleData), "\n")

	bio := []string{
		"",
		"★ Software Engineer",
		"★ Building elegant tools",
		"★ Crafting terminal experiences",
		"",
	}

	return &LandingModel{
		portrait: portrait,
		title:    title,
		bio:      bio,
	}
}

func (m *LandingModel) Init() tea.Cmd {
	return nil
}

func (m *LandingModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			m.quitting = true
			return m, tea.Quit

		case "left", "h":
			if m.selected > 0 {
				m.selected--
			} else {
				m.selected = navItem(len(navNames) - 1)
			}

		case "right", "l":
			if m.selected < navItem(len(navNames)-1) {
				m.selected++
			} else {
				m.selected = 0
			}

		case "enter":
			// Navigate to selected section
			return m, nil
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}

	return m, nil
}

func (m *LandingModel) View() string {
	if m.quitting {
		return "Goodbye!\n"
	}

	if m.width == 0 {
		return "Loading..."
	}

	// Calculate layout
	leftColWidth := 55
	rightColWidth := m.width - leftColWidth - 5

	// Build view
	var b strings.Builder

	// Render rows
	for i := 0; i < len(m.portrait)+8; i++ {
		// Left column: portrait
		if i < len(m.portrait) {
			b.WriteString(lipgloss.NewStyle().Width(leftColWidth).Render(m.portrait[i]))
		} else {
			b.WriteString(strings.Repeat(" ", leftColWidth))
		}

		b.WriteString("   ") // Gap

		// Right column: title and bio
		if i < len(m.title) {
			// Render title line
			titleLine := strings.TrimSpace(m.title[i])
			padding := (rightColWidth - lipgloss.Width(titleLine)) / 2
			if padding > 0 {
				b.WriteString(strings.Repeat(" ", padding))
			}

			b.WriteString(titleStyle.Render(titleLine))
		} else if i >= len(m.title)+2 && i < len(m.title)+2+len(m.bio) {
			bioIdx := i - (len(m.title) + 2)
			if bioIdx < len(m.bio) {
				padding := (rightColWidth - lipgloss.Width(m.bio[bioIdx])) / 2
				if padding > 0 {
					b.WriteString(strings.Repeat(" ", padding))
				}
				b.WriteString(bioStyle.Render(m.bio[bioIdx]))
			}
		}

		b.WriteString("\n")
	}

	// Navigation
	b.WriteString("\n")
	navRow := ""
	for i, name := range navNames {
		if i == int(m.selected) {
			navRow += navSelectedStyle.Render(name) + "  "
		} else {
			navRow += navStyle.Render(name) + "  "
		}
	}
	b.WriteString(lipgloss.NewStyle().Width(m.width).Align(lipgloss.Center).Render(navRow))

	// Footer
	b.WriteString("\n\n")
	b.WriteString(footerStyle.Render("[← → to select · enter to open · q to quit]"))

	return b.String()
}
