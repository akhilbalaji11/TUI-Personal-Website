package ui

import (
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-runewidth"
)

func envBrailleCellMultiplier() int {
	switch strings.TrimSpace(os.Getenv("BRAILLE_CELL_WIDTH")) {
	case "2":
		return 2
	default:
		return 1
	}
}

// runewidthCells counts terminal cells for plain text, optionally counting each
// braille codepoint (U+2800–U+28FF) as two cells for terminals that draw them wide.
func runewidthCellsPlain(s string) int {
	if envBrailleCellMultiplier() == 2 {
		w := 0
		for _, r := range s {
			if r >= 0x2800 && r <= 0x28FF {
				w += 2
				continue
			}
			w += runewidth.RuneWidth(r)
		}
		return w
	}
	return runewidth.StringWidth(s)
}

// portraitDisplayWidth estimates how many terminal cells a line occupies.
func portraitDisplayWidth(s string) int {
	if s == "" {
		return 0
	}
	if strings.Contains(s, "\x1b") {
		aw := ansi.StringWidth(s)
		st := ansi.Strip(s)
		rw := runewidthCellsPlain(st)
		if rw > aw {
			return rw
		}
		return aw
	}
	rw := runewidthCellsPlain(s)
	lw := lipgloss.Width(s)
	if lw > rw {
		return lw
	}
	return rw
}

// normalizePortraitLine uses portrait.txt as-is: only swap blank braille for ASCII space
// when the line has no ANSI (ascii-image-converter -C output must not be altered).
func normalizePortraitLine(line string) string {
	if strings.Contains(line, "\x1b") {
		return line
	}
	runes := []rune(line)
	for i, r := range runes {
		if r == '\u2800' {
			runes[i] = ' '
		}
	}
	return string(runes)
}

// fitCenteredPortraitLine pads left+right so the row is balanced in the terminal.
func fitCenteredPortraitLine(line string, w int) string {
	line = normalizePortraitLine(line)
	if portraitDisplayWidth(line) > w {
		line = ansi.Truncate(line, w, "")
	}
	dw := portraitDisplayWidth(line)
	if dw >= w {
		return line
	}
	pad := w - dw
	left := pad / 2
	right := pad - left
	return strings.Repeat(" ", left) + line + strings.Repeat(" ", right)
}
