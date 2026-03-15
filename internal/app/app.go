package app

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/wish"
	"github.com/charmbracelet/ssh"
	"ssh-tui-website/internal/content"
	"ssh-tui-website/internal/ui"
)

type AppState int

const (
	stateLanding AppState = iota
	stateCreations
	stateReflections
	stateContacts
)

type Model struct {
	state        AppState
	landing      *ui.LandingModel
	creations    *ui.SectionModel
	reflections  *ui.SectionModel
	contacts     *ui.SectionModel
}

func (m *Model) Init() tea.Cmd {
	return m.landing.Init()
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			// Quit from any state
			if m.state == stateLanding {
				return m.landing.Update(msg)
			} else {
				return m.getCurrentModel().Update(msg)
			}

		case "enter":
			// Navigate to section from landing
			if m.state == stateLanding {
				switch m.landing.GetSelected() {
				case 0: // Creations
					m.state = stateCreations
					return m, m.creations.Init()
				case 1: // Reflections
					m.state = stateReflections
					return m, m.reflections.Init()
				case 2: // Contacts
					m.state = stateContacts
					return m, m.contacts.Init()
				}
			}

		case "esc", "backspace":
			// Return to landing from section
			if m.state != stateLanding {
				m.state = stateLanding
				return m, nil
			}
		}

	case tea.WindowSizeMsg:
		// Propagate to current model
		return m.getCurrentModel().Update(msg)
	}

	// Route to current model
	return m.getCurrentModel().Update(msg)
}

func (m *Model) View() string {
	return m.getCurrentModel().View()
}

func (m *Model) getCurrentModel() tea.Model {
	switch m.state {
	case stateCreations:
		return m.creations
	case stateReflections:
		return m.reflections
	case stateContacts:
		return m.contacts
	default:
		return m.landing
	}
}

func NewModel() (*Model, error) {
	// Load content
	_, err := content.LoadProfile("")
	if err != nil {
		return nil, err
	}

	creations, err := content.LoadCreations("")
	if err != nil {
		return nil, err
	}

	reflections, err := content.LoadReflections("")
	if err != nil {
		return nil, err
	}

	contacts, err := content.LoadContacts("")
	if err != nil {
		return nil, err
	}

	return &Model{
		state:       stateLanding,
		landing:     ui.NewLandingModel(),
		creations:   ui.NewCreationsModel(creations),
		reflections: ui.NewReflectionsModel(reflections),
		contacts:    ui.NewContactsModel(contacts),
	}, nil
}

// BubbleTeaHandler creates a Wish middleware that serves the Bubble Tea app
func BubbleTeaHandler() wish.Middleware {
	return func(h ssh.Handler) ssh.Handler {
		return func(s ssh.Session) {
			model, err := NewModel()
			if err != nil {
				// Fallback error message
				fmt.Fprintln(s, "Failed to load content:", err)
				h(s)
				return
			}

			// Create Bubble Tea program
			p := tea.NewProgram(
				model,
				tea.WithInput(s),
				tea.WithOutput(s),
			)

			// Run and check for errors
			if _, err := p.Run(); err != nil {
				fmt.Fprintln(s, "Error running app:", err)
				h(s)
				return
			}

			h(s)
		}
	}
}
