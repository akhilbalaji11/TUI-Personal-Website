package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func repeatPortraitLines(n int, s string) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = s
	}
	return out
}

func TestPortraitViewportHeight(t *testing.T) {
	m := &LandingModel{
		height: 24,
		title:  []string{"l1", "l2", "l3"}, // 3 lines
	}
	// overhead = 3 + 3 = 6, vh = 18
	if got := m.portraitViewportHeight(); got != 18 {
		t.Fatalf("portraitViewportHeight() = %d, want 18", got)
	}
}

func TestPortraitScrollClamping(t *testing.T) {
	m := &LandingModel{
		height:   20,
		title:    []string{"a", "b"},
		portrait: repeatPortraitLines(50, "x"),
	}
	// vh = 20 - 5 = 15, maxScroll = 35
	if m.maxPortraitScroll() != 35 {
		t.Fatalf("maxPortraitScroll = %d, want 35", m.maxPortraitScroll())
	}
	m.portraitScroll = 100
	m.clampPortraitScroll()
	if m.portraitScroll != 35 {
		t.Fatalf("after clamp portraitScroll = %d, want 35", m.portraitScroll)
	}
}

func TestLandingUpdateScrollKeys(t *testing.T) {
	m := &LandingModel{
		height:   20,
		title:    []string{"a", "b"},
		portrait: repeatPortraitLines(50, "x"),
	}
	m.portraitScroll = 10
	// down should increase until max
	for i := 0; i < 50; i++ {
		m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
		m = m2.(*LandingModel)
	}
	maxS := m.maxPortraitScroll()
	if m.portraitScroll != maxS {
		t.Fatalf("after many j, portraitScroll = %d, want max %d", m.portraitScroll, maxS)
	}
	// up back to 0
	for i := 0; i < 200; i++ {
		m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyUp})
		m = m2.(*LandingModel)
		if m.portraitScroll == 0 {
			break
		}
	}
	if m.portraitScroll != 0 {
		t.Fatalf("after up keys, portraitScroll = %d, want 0", m.portraitScroll)
	}
}
