package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	// Load assets
	portrait, err := os.ReadFile("assets/generated/portrait.txt")
	if err != nil {
		panic(err)
	}

	title, err := os.ReadFile("assets/generated/title.txt")
	if err != nil {
		panic(err)
	}

	// Bio text
	bio := []string{
		"",
		"★ Software Engineer",
		"★ Building elegant tools",
		"★ Crafting terminal experiences",
		"",
	}

	// Build mock
	var mock strings.Builder

	// Clear screen
	mock.WriteString("\033[2J\033[H")

	// Split portrait into lines
	portraitLines := strings.Split(strings.TrimSpace(string(portrait)), "\n")
	titleLines := strings.Split(string(title), "\n")

	// Calculate centering
	termWidth := 120
	leftColWidth := 55
	rightColWidth := termWidth - leftColWidth - 5

	// Render two-column layout
	maxLines := max(len(portraitLines), len(titleLines)+2+len(bio))
	for i := 0; i < maxLines; i++ {
		// Left column: portrait
		if i < len(portraitLines) {
			mock.WriteString(fmt.Sprintf("%-55s", portraitLines[i]))
		} else {
			mock.WriteString(strings.Repeat(" ", 55))
		}

		mock.WriteString("   ") // Gap

		// Right column: title and bio
		if i < len(titleLines) {
			// Center title in right column
			titleLine := strings.TrimSpace(titleLines[i])
			padding := (rightColWidth - len(titleLine)) / 2
			if padding > 0 {
				mock.WriteString(strings.Repeat(" ", padding))
			}
			mock.WriteString("\033[36m") // Cyan
			mock.WriteString(titleLine)
			mock.WriteString("\033[0m") // Reset
		} else if i >= len(titleLines)+2 && i < len(titleLines)+2+len(bio) {
			bioIdx := i - (len(titleLines) + 2)
			if bioIdx < len(bio) {
				padding := (rightColWidth - len(bio[bioIdx])) / 2
				if padding > 0 {
					mock.WriteString(strings.Repeat(" ", padding))
				}
				mock.WriteString(bio[bioIdx])
			}
		}

		mock.WriteString("\n")
	}

	// Navigation
	mock.WriteString("\n")
	mock.WriteString(strings.Repeat(" ", 35))
	mock.WriteString("[Creations]  [Reflections]  [Contacts]\n")

	// Footer
	mock.WriteString("\n")
	mock.WriteString("\033[90m") // Gray
	mock.WriteString("[← → to select · enter to open · q to quit]")
	mock.WriteString("\033[0m") // Reset
	mock.WriteString("\n")

	// Print mock
	fmt.Print(mock.String())
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
