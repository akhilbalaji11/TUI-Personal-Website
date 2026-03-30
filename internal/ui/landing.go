package ui

import (
	"math/rand"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"ssh-tui-website/internal/content"
)

type navItem int

const (
	aboutNav navItem = iota
	creationsNav
	contactsNav
)

var navNames = []string{"About", "Creations", "Contacts"}

var starGlyphs = []string{"✦", "◇", "*", "+", "·", "✧", "◆", "⟡"}

var starFadeColors = []lipgloss.Color{
	lipgloss.Color("236"),
	lipgloss.Color("94"),
	lipgloss.Color("130"),
	lipgloss.Color("172"),
	lipgloss.Color("208"),
	lipgloss.Color("214"),
	lipgloss.Color("220"),
}

type Star struct {
	X, Y   int
	Glyph  int
	Phase  int
	MaxAge int
}

type tickMsg time.Time

func tickCmd() tea.Cmd {
	return tea.Tick(150*time.Millisecond, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

type LandingModel struct {
	width          int
	height         int
	selected       navItem
	quitting       bool
	portrait       []string
	portraitScroll int // first visible portrait line when portrait is taller than viewport
	title          []string
	stars          []Star
	rng            *rand.Rand
	starZoneW      int
	starZoneH      int
}

func (m *LandingModel) GetSelected() int {
	return int(m.selected)
}

func (m *LandingModel) SetSize(w, h int) {
	if w > 0 {
		m.width = w
	}
	if h > 0 {
		m.height = h
	}
	m.clampPortraitScroll()
}

// portraitViewportHeight is how many portrait lines fit under the title/nav/footer.
func (m *LandingModel) portraitViewportHeight() int {
	h := m.height
	if h == 0 {
		h = 40
	}
	titleZoneHeight := len(m.title)
	overhead := titleZoneHeight + 3
	vh := h - overhead
	if vh < 1 {
		vh = 1
	}
	return vh
}

func (m *LandingModel) maxPortraitScroll() int {
	vh := m.portraitViewportHeight()
	n := len(m.portrait)
	if n <= vh {
		return 0
	}
	return n - vh
}

func (m *LandingModel) clampPortraitScroll() {
	maxS := m.maxPortraitScroll()
	if m.portraitScroll > maxS {
		m.portraitScroll = maxS
	}
	if m.portraitScroll < 0 {
		m.portraitScroll = 0
	}
}

func NewLandingModel(profile *content.Profile) *LandingModel {
	portraitData, _ := os.ReadFile("assets/generated/portrait.txt")
	portraitRaw := strings.TrimRight(string(portraitData), "\n")
	portraitRaw = strings.ReplaceAll(portraitRaw, "\r\n", "\n")
	portrait := strings.Split(portraitRaw, "\n")

	titleData, _ := os.ReadFile("assets/generated/title.txt")
	titleRaw := strings.TrimRight(string(titleData), "\n")
	title := strings.Split(titleRaw, "\n")

	titleWidth := 0
	for _, line := range title {
		if w := lipgloss.Width(line); w > titleWidth {
			titleWidth = w
		}
	}

	starZoneW := titleWidth + 16
	// Match title grid height (padding 0 + title + 0) so stars align with buildTitleZone
	starZoneH := len(title)

	return &LandingModel{
		width:     120,
		height:    40,
		portrait:  portrait,
		title:     title,
		rng:       rand.New(rand.NewSource(time.Now().UnixNano())),
		starZoneW: starZoneW,
		starZoneH: starZoneH,
	}
}

func (m *LandingModel) Init() tea.Cmd {
	return tickCmd()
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
		case "up", "k":
			if m.portraitScroll > 0 {
				m.portraitScroll--
			}
		case "down", "j":
			if maxS := m.maxPortraitScroll(); m.portraitScroll < maxS {
				m.portraitScroll++
			}
		case "enter":
			return m, nil
		}
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.clampPortraitScroll()
	case tickMsg:
		m.updateStars()
		return m, tickCmd()
	}
	return m, nil
}

func (m *LandingModel) updateStars() {
	alive := m.stars[:0]
	for i := range m.stars {
		m.stars[i].Phase++
		if m.stars[i].Phase < m.stars[i].MaxAge {
			alive = append(alive, m.stars[i])
		}
	}
	m.stars = alive

	maxStars := 15
	if len(m.stars) < maxStars {
		toSpawn := 2
		if m.rng.Intn(2) == 0 {
			toSpawn = 3
		}
		for i := 0; i < toSpawn && len(m.stars) < maxStars; i++ {
			x := m.rng.Intn(m.starZoneW)
			y := m.rng.Intn(m.starZoneH)
			m.stars = append(m.stars, Star{
				X:      x,
				Y:      y,
				Glyph:  m.rng.Intn(len(starGlyphs)),
				Phase:  0,
				MaxAge: 6 + m.rng.Intn(8),
			})
		}
	}
}

func (m *LandingModel) View() string {
	if m.quitting {
		return ""
	}

	w := m.width
	h := m.height
	if w == 0 {
		w = 120
		h = 40
	}

	maxPortraitH := m.portraitViewportHeight()
	m.clampPortraitScroll()

	portraitLines := m.portrait
	start := m.portraitScroll
	end := start + maxPortraitH
	if start > len(portraitLines) {
		start = len(portraitLines)
	}
	if end > len(portraitLines) {
		end = len(portraitLines)
	}
	portraitLines = portraitLines[start:end]

	// Portrait: exact bytes from portrait.txt (plus blank-braille→space when not ANSI).
	// Each row padded to terminal width w so the block aligns with the title (no right-shift).
	var portraitBlock strings.Builder
	for i, line := range portraitLines {
		portraitBlock.WriteString(fitCenteredPortraitLine(line, w))
		if i < len(portraitLines)-1 {
			portraitBlock.WriteString("\n")
		}
	}

	titleZone := m.buildTitleZone(w)
	navRow := lipgloss.NewStyle().Width(w).Align(lipgloss.Center).Render(m.buildNavRow())
	footerText := "[← → to select · enter to open · q to quit]"
	if m.maxPortraitScroll() > 0 {
		footerText = "[↑ ↓ scroll portrait · ← → select tab · enter · q quit]"
	}
	footer := lipgloss.NewStyle().Width(w).Align(lipgloss.Center).Render(
		footerStyle.Render(footerText),
	)

	// Left-join so portrait/title share one column; avoids re-centering a too-narrow measured block.
	mainContent := lipgloss.JoinVertical(
		lipgloss.Left,
		portraitBlock.String(),
		titleZone,
		navRow,
		"",
		footer,
	)

	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, mainContent)
}

func (m *LandingModel) buildTitleZone(width int) string {
	titleLines := m.title
	titleHeight := len(titleLines)
	paddingAbove := 0
	paddingBelow := 0
	zoneHeight := paddingAbove + titleHeight + paddingBelow

	zoneW := m.starZoneW
	if zoneW > width {
		zoneW = width
	}

	type cell struct {
		ch    string
		style lipgloss.Style
	}
	grid := make([][]cell, zoneHeight)
	for row := range grid {
		grid[row] = make([]cell, zoneW)
		for col := range grid[row] {
			grid[row][col] = cell{ch: " ", style: lipgloss.NewStyle()}
		}
	}

	titleWidth := 0
	for _, line := range titleLines {
		if tw := lipgloss.Width(strings.TrimRight(line, " \t")); tw > titleWidth {
			titleWidth = tw
		}
	}
	if titleWidth > zoneW {
		titleWidth = zoneW
	}
	titleOffset := (zoneW - titleWidth) / 2
	if titleOffset < 0 {
		titleOffset = 0
	}

	for i, line := range titleLines {
		row := paddingAbove + i
		trimmed := strings.TrimRight(line, " \t")
		for col, ch := range trimmed {
			gridCol := col + titleOffset
			if gridCol < zoneW && row < zoneHeight {
				grid[row][gridCol] = cell{ch: string(ch), style: titleStyle}
			}
		}
	}

	for _, star := range m.stars {
		if star.Y >= 0 && star.Y < zoneHeight && star.X >= 0 && star.X < zoneW {
			existing := grid[star.Y][star.X]
			if existing.ch == " " {
				colorIdx := m.getStarColorIndex(star)
				glyph := starGlyphs[star.Glyph]
				grid[star.Y][star.X] = cell{
					ch:    glyph,
					style: lipgloss.NewStyle().Foreground(starFadeColors[colorIdx]),
				}
			}
		}
	}

	var parts []string
	for _, row := range grid {
		var line strings.Builder
		for _, c := range row {
			line.WriteString(c.style.Render(c.ch))
		}
		parts = append(parts, line.String())
	}

	zone := lipgloss.JoinVertical(lipgloss.Left, parts...)
	return lipgloss.NewStyle().Width(width).Align(lipgloss.Center).Render(zone)
}

func (m *LandingModel) getStarColorIndex(star Star) int {
	maxColor := len(starFadeColors) - 1
	half := star.MaxAge / 2
	if half == 0 {
		half = 1
	}

	if star.Phase < half {
		idx := star.Phase * maxColor / half
		if idx > maxColor {
			idx = maxColor
		}
		return idx
	}
	remaining := star.MaxAge - star.Phase
	idx := remaining * maxColor / half
	if idx > maxColor {
		idx = maxColor
	}
	if idx < 0 {
		idx = 0
	}
	return idx
}

func (m *LandingModel) buildNavRow() string {
	var items []string
	for i, name := range navNames {
		if i == int(m.selected) {
			marker := navMarkerStyle.Render("✦ ")
			items = append(items, marker+navSelectedStyle.Render(name))
		} else {
			items = append(items, navStyle.Render(name))
		}
	}
	return lipgloss.JoinHorizontal(lipgloss.Center, items...)
}