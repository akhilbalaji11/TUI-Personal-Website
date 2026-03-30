package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"ssh-tui-website/internal/content"
)

type SectionModel struct {
	title    string
	items    []string
	width    int
	height   int
	quitting bool
	scroll   int
}

func osc8Link(url, label string) string {
	return fmt.Sprintf("\x1b]8;;%s\x1b\\%s\x1b]8;;\x1b\\", url, label)
}

func NewAboutModel(profile *content.Profile) *SectionModel {
	items := make([]string, 0)
	for _, paragraph := range profile.Bio {
		items = append(items,
			aboutBodyStyle.Render(paragraph),
			"",
		)
	}
	return &SectionModel{title: "About", items: items, width: 120, height: 40}
}

func NewCreationsModel(creations *content.Creations) *SectionModel {
	items := make([]string, 0)
	for _, p := range creations.Projects {
		items = append(items,
			itemTitleStyle.Render(p.Title),
			itemDescStyle.Render(p.Description),
		)
		if p.URL != "" {
			link := osc8Link(p.URL, p.URL)
			items = append(items,
				lipgloss.NewStyle().Foreground(greenColor).Bold(true).Render("View → ")+link,
			)
		}
		items = append(items, "")
	}
	return &SectionModel{title: "Creations", items: items, width: 120, height: 40}
}

func NewContactsModel(contacts *content.Contacts) *SectionModel {
	items := make([]string, 0, len(contacts.Links)*3)
	for _, c := range contacts.Links {
		items = append(items,
			itemTitleStyle.Render(c.Label+":"),
		)
		if c.URL != "" {
			linked := osc8Link(c.URL, c.Value)
			items = append(items,
				"  "+linked,
			)
		} else {
			items = append(items,
				itemDescStyle.Render("  "+c.Value),
			)
		}
		items = append(items, "")
	}
	return &SectionModel{title: "Contacts", items: items, width: 120, height: 40}
}

func (m *SectionModel) Init() tea.Cmd {
	return nil
}

func (m *SectionModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			m.quitting = true
			return m, tea.Quit
		case "esc", "backspace":
			return m, nil
		case "up", "k":
			if m.scroll > 0 {
				m.scroll--
			}
		case "down", "j":
			m.scroll++
		}
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}
	return m, nil
}

func (m *SectionModel) View() string {
	if m.quitting {
		return ""
	}

	w := m.width
	h := m.height
	if w == 0 {
		w = 120
		h = 40
	}

	var b strings.Builder

	b.WriteString(sectionTitleStyle.Render(m.title))
	b.WriteString("\n")
	b.WriteString(lipgloss.NewStyle().Foreground(mutedColor).Render(strings.Repeat("─", min(40, w-8))))
	b.WriteString("\n\n")

	visibleItems := m.items
	if m.scroll > 0 && m.scroll < len(visibleItems) {
		visibleItems = visibleItems[m.scroll:]
	}

	maxLines := h - 10
	lineCount := 0
	for _, item := range visibleItems {
		if lineCount >= maxLines {
			break
		}
		b.WriteString(item)
		b.WriteString("\n")
		lineCount++
	}

	b.WriteString("\n")
	b.WriteString(footerStyle.Render("[↑ ↓ to scroll · esc/backspace to return · q to quit]"))

	content := lipgloss.NewStyle().
		Padding(1, 4).
		Width(w).
		Render(b.String())

	return lipgloss.Place(w, h, lipgloss.Left, lipgloss.Top, content)
}
