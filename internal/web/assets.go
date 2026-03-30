package web

import (
	"fmt"
	"html"
	"html/template"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"
)

func loadPortrait(path string) ([]template.HTML, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read portrait: %w", err)
	}

	lines := strings.Split(strings.ReplaceAll(strings.TrimRight(string(raw), "\n"), "\r\n", "\n"), "\n")
	rendered := make([]template.HTML, 0, len(lines))
	for _, line := range lines {
		rendered = append(rendered, renderANSILine(line))
	}
	return rendered, nil
}

func loadTitle(path string) ([]string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read title: %w", err)
	}

	return strings.Split(strings.ReplaceAll(strings.TrimRight(string(raw), "\n"), "\r\n", "\n"), "\n"), nil
}

func renderANSILine(line string) template.HTML {
	var out strings.Builder
	var segment strings.Builder
	currentColor := ""

	flush := func() {
		if segment.Len() == 0 {
			return
		}

		text := html.EscapeString(segment.String())
		if currentColor == "" {
			out.WriteString(text)
		} else {
			out.WriteString(`<span style="color:`)
			out.WriteString(currentColor)
			out.WriteString(`">`)
			out.WriteString(text)
			out.WriteString(`</span>`)
		}
		segment.Reset()
	}

	for i := 0; i < len(line); {
		if line[i] == '\x1b' {
			flush()
			nextColor, advance, ok := parseSGR(line[i:], currentColor)
			if ok {
				currentColor = nextColor
				i += advance
				continue
			}
		}

		r, size := utf8.DecodeRuneInString(line[i:])
		if r == utf8.RuneError && size == 1 {
			i++
			continue
		}
		if r == '\u2800' {
			segment.WriteByte(' ')
		} else {
			segment.WriteRune(r)
		}
		i += size
	}

	flush()
	return template.HTML(out.String())
}

func parseSGR(input string, currentColor string) (string, int, bool) {
	if len(input) < 2 || input[0] != '\x1b' || input[1] != '[' {
		return currentColor, 0, false
	}

	end := 2
	for end < len(input) && ((input[end] >= '0' && input[end] <= '9') || input[end] == ';') {
		end++
	}
	if end >= len(input) || input[end] != 'm' {
		return currentColor, 0, false
	}

	codes := []int{0}
	payload := input[2:end]
	if payload != "" {
		parts := strings.Split(payload, ";")
		codes = make([]int, 0, len(parts))
		for _, part := range parts {
			value, err := strconv.Atoi(part)
			if err != nil {
				continue
			}
			codes = append(codes, value)
		}
		if len(codes) == 0 {
			codes = []int{0}
		}
	}

	color := currentColor
	for i := 0; i < len(codes); i++ {
		switch codes[i] {
		case 0, 39:
			color = ""
		case 38:
			if i+2 < len(codes) && codes[i+1] == 5 {
				color = ansi256Hex(codes[i+2])
				i += 2
			}
		}
	}

	return color, end + 1, true
}

func ansi256Hex(code int) string {
	type rgb struct {
		r int
		g int
		b int
	}

	base := []rgb{
		{0, 0, 0}, {128, 0, 0}, {0, 128, 0}, {128, 128, 0},
		{0, 0, 128}, {128, 0, 128}, {0, 128, 128}, {192, 192, 192},
		{128, 128, 128}, {255, 0, 0}, {0, 255, 0}, {255, 255, 0},
		{0, 0, 255}, {255, 0, 255}, {0, 255, 255}, {255, 255, 255},
	}

	var color rgb
	switch {
	case code < 0:
		color = base[0]
	case code < 16:
		color = base[code]
	case code < 232:
		cube := []int{0, 95, 135, 175, 215, 255}
		idx := code - 16
		color = rgb{
			r: cube[idx/36],
			g: cube[(idx/6)%6],
			b: cube[idx%6],
		}
	default:
		level := 8 + (code-232)*10
		color = rgb{r: level, g: level, b: level}
	}

	return fmt.Sprintf("#%02x%02x%02x", color.r, color.g, color.b)
}
