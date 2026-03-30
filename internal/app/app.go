package app

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish"
	wishbt "github.com/charmbracelet/wish/bubbletea"
	"github.com/muesli/termenv"
	"ssh-tui-website/internal/content"
	"ssh-tui-website/internal/ui"
)

type AppState int

const (
	stateLanding AppState = iota
	stateAbout
	stateCreations
	stateContacts
)

type Model struct {
	state     AppState
	landing   *ui.LandingModel
	about     *ui.SectionModel
	creations *ui.SectionModel
	contacts  *ui.SectionModel
}

func (m *Model) Init() tea.Cmd {
	return m.landing.Init()
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit

		case "enter":
			if m.state == stateLanding {
				switch m.landing.GetSelected() {
				case 0:
					m.state = stateAbout
					return m, nil
				case 1:
					m.state = stateCreations
					return m, nil
				case 2:
					m.state = stateContacts
					return m, nil
				}
			}

		case "esc", "backspace":
			if m.state != stateLanding {
				m.state = stateLanding
				return m, m.landing.Init()
			}
		}

	case tea.WindowSizeMsg:
		m.landing.Update(msg)
		m.about.Update(msg)
		m.creations.Update(msg)
		m.contacts.Update(msg)
		return m, nil
	}

	switch m.state {
	case stateAbout:
		model, cmd := m.about.Update(msg)
		m.about = model.(*ui.SectionModel)
		return m, cmd
	case stateCreations:
		model, cmd := m.creations.Update(msg)
		m.creations = model.(*ui.SectionModel)
		return m, cmd
	case stateContacts:
		model, cmd := m.contacts.Update(msg)
		m.contacts = model.(*ui.SectionModel)
		return m, cmd
	default:
		model, cmd := m.landing.Update(msg)
		m.landing = model.(*ui.LandingModel)
		return m, cmd
	}
}

func (m *Model) View() string {
	switch m.state {
	case stateAbout:
		return m.about.View()
	case stateCreations:
		return m.creations.View()
	case stateContacts:
		return m.contacts.View()
	default:
		return m.landing.View()
	}
}

func NewModel() (*Model, error) {
	profile, err := content.LoadProfile("")
	if err != nil {
		return nil, err
	}

	creations, err := content.LoadCreations("")
	if err != nil {
		return nil, err
	}

	contacts, err := content.LoadContacts("")
	if err != nil {
		return nil, err
	}

	return &Model{
		state:     stateLanding,
		landing:   ui.NewLandingModel(profile),
		about:     ui.NewAboutModel(profile),
		creations: ui.NewCreationsModel(creations),
		contacts:  ui.NewContactsModel(contacts),
	}, nil
}

func teaHandler(sess ssh.Session) (tea.Model, []tea.ProgramOption) {
	model, err := NewModel()
	if err != nil {
		fmt.Fprintln(sess, "Failed to load content:", err)
		return nil, nil
	}

	pty, _, _ := sess.Pty()
	model.landing.SetSize(pty.Window.Width, pty.Window.Height)

	return model, []tea.ProgramOption{tea.WithAltScreen()}
}

func BubbleTeaHandler() wish.Middleware {
	return wishbt.MiddlewareWithColorProfile(teaHandler, termenv.ANSI256)
}
