package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"ssh-tui-website/internal/content"
)

type SectionModel struct {
	title    string
	items    []string
	width    int
	height   int
	quitting bool
}

func NewCreationsModel(creations *content.Creations) *SectionModel {
	items := make([]string, 0, len(creations.Projects)*3)
	for _, p := range creations.Projects {
		items = append(items,
			itemTitleStyle.Render(p.Title),
			itemDescStyle.Render("  "+p.Description),
			"",
		)
	}

	return &SectionModel{
		title: "Creations",
		items: items,
	}
}

func NewReflectionsModel(reflections *content.Reflections) *SectionModel {
	items := make([]string, 0, len(reflections.Writings)*3)
	for _, w := range reflections.Writings {
		items = append(items,
			itemTitleStyle.Render(w.Title+" ("+w.Date+")"),
			itemDescStyle.Render("  "+w.Excerpt),
			"",
		)
	}

	return &SectionModel{
		title: "Reflections",
		items: items,
	}
}

func NewContactsModel(contacts *content.Contacts) *SectionModel {
	items := make([]string, 0, len(contacts.Links)*2)
	for _, c := range contacts.Links {
		items = append(items,
			itemTitleStyle.Render(c.Label+":"),
			itemDescStyle.Render("  "+c.Value),
		)
	}

	return &SectionModel{
		title: "Contacts",
		items: items,
	}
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
			// Return to landing - handled by parent
			return m, nil
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}

	return m, nil
}

func (m *SectionModel) View() string {
	if m.quitting {
		return "Goodbye!\n"
	}

	var b strings.Builder

	// Title
	b.WriteString(sectionTitleStyle.Render(m.title))
	b.WriteString("\n\n")

	// Content
	for _, item := range m.items {
		b.WriteString(item)
		b.WriteString("\n")
	}

	// Footer
	b.WriteString("\n\n")
	b.WriteString(footerStyle.Render("[esc/backspace to return · q to quit]"))

	return b.String()
}
