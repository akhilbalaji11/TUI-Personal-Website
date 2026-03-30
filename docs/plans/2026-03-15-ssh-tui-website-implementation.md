# SSH TUI Personal Website Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build an SSH-accessible terminal personal website that displays a polished TUI portfolio with portrait art, FIGlet title, and navigable sections.

**Architecture:** Go server using Charmbracelet Wish for SSH handling, Bubble Tea for TUI, Lip Gloss for styling. Each SSH connection spawns an isolated Bubble Tea session serving read-only portfolio content from YAML configs.

**Tech Stack:** Go 1.21+, Wish, Bubble Tea, Lip Glow, FIGlet, Fly.io deployment

---

## Phase 1: Codebase Setup

### Task 1.1: Initialize Go Module

**Files:**
- Create: `go.mod`
- Create: `.gitignore`

**Step 1: Initialize Go module**

```bash
cd "c:\Users\Akhil\PersonalProjects\TUI Personal Website"
go mod init ssh-tui-website
```

**Step 2: Create .gitignore**

Create `.gitignore`:
```gitignore
# Binaries
*.exe
*.exe~
*.dll
*.so
*.dylib
ssh-tui-website

# Test files
*.test

# Go workspace
go.work
go.work.sum

# Generated assets (will be regenerated)
/assets/generated/*.txt

# SSH host key (never commit this)
host_key
*.pem

# IDE
.vscode/
.idea/
*.swp
*.swo

# OS
.DS_Store
Thumbs.db

# Fly.io
.fly/
```

**Step 3: Commit**

```bash
git add go.mod .gitignore
git commit -m "chore: initialize Go module and gitignore"
```

---

### Task 1.2: Install Dependencies

**Files:**
- Modify: `go.mod`

**Step 1: Install core dependencies**

```bash
cd "c:\Users\Akhil\PersonalProjects\TUI Personal Website"
go get github.com/charmbracelet/wish@latest
go get github.com/charmbracelet/bubbletea@latest
go get github.com/charmbracelet/lipgloss@latest
go get github.com/charmbracelet/ssh@latest
go get gopkg.in/yaml.v3@latest
go get github.com/mattn/go-runewidth@latest
```

**Step 2: Install FIGlet library**

```bash
go get github.com/common-noodle/figlet@latest
```

**Step 3: Install image processing for ASCII art**

```bash
go get github.com/disintegration/imaging@latest
go set image/png@latest
```

**Step 4: Tidy dependencies**

```bash
go mod tidy
```

**Step 5: Commit**

```bash
git add go.mod go.sum
git commit -m "chore: install Wish, Bubble Tea, Lip Gloss, and dependencies"
```

---

### Task 1.3: Create Directory Structure

**Files:**
- Create: `cmd/server/main.go`
- Create: `internal/app/`
- Create: `internal/ui/`
- Create: `internal/content/`
- Create: `internal/assets/`
- Create: `assets/source/`
- Create: `assets/generated/`
- Create: `content/`
- Create: `scripts/`
- Create: `design/`
- Create: `docs/`

**Step 1: Create all directories**

```bash
cd "c:\Users\Akhil\PersonalProjects\TUI Personal Website"
mkdir -p cmd/server
mkdir -p internal/app
mkdir -p internal/ui
mkdir -p internal/content
mkdir -p internal/assets
mkdir -p assets/source
mkdir -p assets/generated
mkdir -p content
mkdir -p scripts
mkdir -p design
```

**Step 2: Create placeholder main.go**

Create `cmd/server/main.go`:
```go
package main

func main() {
	// TODO: Implement SSH server
}
```

**Step 3: Commit**

```bash
git add cmd/server/main.go
git commit -m "chore: create project directory structure"
```

---

### Task 1.4: Create Content Configuration Files

**Files:**
- Create: `content/profile.yaml`
- Create: `content/creations.yaml`
- Create: `content/reflections.yaml`
- Create: `content/contacts.yaml`

**Step 1: Create profile configuration**

Create `content/profile.yaml`:
```yaml
name: "AKHIL"
tagline: "Building elegant software experiences"
bio:
  - "Software engineer crafting thoughtful interfaces and systems."
  - "Currently focused on developer tools and terminal-native experiences."
  - "Believes in the power of constraints to spark creativity."
```

**Step 2: Create projects configuration**

Create `content/creations.yaml`:
```yaml
projects:
  - title: "Terminal Portfolio Generator"
    description: "A tool that converts personal data into beautiful ASCII art portfolios served over SSH."
    url: "https://github.com/username/terminal-portfolio"
    tags: ["go", "ssh", "tui"]

  - title: "CLI Task Manager"
    description: "Elegant task management for the terminal with vim-like navigation."
    url: "https://github.com/username/cli-tasks"
    tags: ["rust", "cli"]

  - title: "Git Workflow Automation"
    description: "Automated branch management and PR workflows for distributed teams."
    url: "https://github.com/username/git-auto"
    tags: ["automation", "git"]

  - title: "Developer Analytics Dashboard"
    description: "Real-time metrics visualization for engineering teams."
    url: "https://github.com/username/dev-analytics"
    tags: ["analytics", "dashboard"]
```

**Step 3: Create writings configuration**

Create `content/reflections.yaml`:
```yaml
writings:
  - title: "The Beauty of Constraints"
    date: "2024-03"
    excerpt: "How terminal UI design teaches us to build more focused, intentional software."
    url: "https://blog.example.com/beauty-of-constraints"

  - title: "SSH as a Platform"
    date: "2024-02"
    excerpt: "Why the world's oldest protocol is still the best fit for certain experiences."
    url: "https://blog.example.com/ssh-as-platform"

  - title: "Learning to Love Go"
    date: "2024-01"
    excerpt: "A recovering functional programmer's journey into practical simplicity."
    url: "https://blog.example.com/learning-go"

  - title: "The Return of the Terminal"
    date: "2023-12"
    excerpt: "Why text interfaces are making a comeback in modern software."
    url: "https://blog.example.com/return-of-terminal"
```

**Step 4: Create contacts configuration**

Create `content/contacts.yaml`:
```yaml
links:
  - label: "Email"
    value: "hello@example.com"
    url: "mailto:hello@example.com"

  - label: "GitHub"
    value: "github.com/akhil"
    url: "https://github.com/akhil"

  - label: "LinkedIn"
    value: "linkedin.com/in/akhil"
    url: "https://linkedin.com/in/akhil"

  - label: "Twitter/X"
    value: "@akhil"
    url: "https://twitter.com/akhil"
```

**Step 5: Commit**

```bash
git add content/
git commit -m "feat: add placeholder content configurations"
```

---

## Phase 2: SSH Host Key Setup

### Task 2.1: Create SSH Key Management

**Files:**
- Create: `internal/app/sshkey.go`

**Step 1: Write SSH key management code**

Create `internal/app/sshkey.go`:
```go
package app

import (
	"crypto/rand"
	"crypto/rsa"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/crypto/ssh"
)

const (
	defaultKeySize = 4096
	defaultKeyPath = "host_key"
)

// GetHostKey loads or generates the SSH host key
func GetHostKey(keyPath string) (ssh.Signer, error) {
	if keyPath == "" {
		keyPath = defaultKeyPath
	}

	// Try to load existing key
	signer, err := loadExistingKey(keyPath)
	if err == nil {
		return signer, nil
	}

	// Generate new key if none exists
	return generateAndSaveKey(keyPath)
}

func loadExistingKey(keyPath string) (ssh.Signer, error) {
	keyBytes, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read host key: %w", err)
	}

	signer, err := ssh.ParsePrivateKey(keyBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse host key: %w", err)
	}

	return signer, nil
}

func generateAndSaveKey(keyPath string) (ssh.Signer, error) {
	// Generate RSA key
	privateKey, err := rsa.GenerateKey(rand.Reader, defaultKeySize)
	if err != nil {
		return nil, fmt.Errorf("failed to generate private key: %w", err)
	}

	// Marshal to PEM
	keyBytes := ssh.MarshalPrivateKey(privateKey, "")

	// Ensure directory exists
	dir := filepath.Dir(keyPath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, fmt.Errorf("failed to create key directory: %w", err)
	}

	// Write key to disk
	if err := os.WriteFile(keyPath, keyBytes, 0600); err != nil {
		return nil, fmt.Errorf("failed to write host key: %w", err)
	}

	// Parse signer
	signer, err := ssh.NewSignerFromKey(privateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to create signer: %w", err)
	}

	fmt.Printf("Generated new SSH host key at: %s\n", keyPath)
	return signer, nil
}
```

**Step 2: Commit**

```bash
git add internal/app/sshkey.go
git commit -m "feat: implement SSH host key generation and persistence"
```

---

### Task 2.2: Create Minimal Wish Server

**Files:**
- Modify: `cmd/server/main.go`

**Step 1: Write minimal SSH server**

Update `cmd/server/main.go`:
```go
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/charmbracelet/wish"
	"github.com/charmbracelet/ssh"
	"ssh-tui-website/internal/app"
)

func main() {
	port := "23231"
	if p := os.Getenv("PORT"); p != "" {
		port = p
	}

	// Load or generate SSH host key
	hostKey, err := app.GetHostKey("")
	if err != nil {
		log.Fatalf("Failed to load host key: %v", err)
	}

	// Create Wish server with minimal middleware
	s, err := wish.NewServer(
		wish.WithAddress(":"+port),
		wish.WithHostKeyPEM(hostKey),
		wish.WithMiddleware(
			func(h ssh.Handler) ssh.Handler {
				return func(s ssh.Session) {
					fmt.Fprintln(s, "SSH TUI Personal Website - Coming Soon!")
					h(s)
				}
			},
		),
	)
	if err != nil {
		log.Fatalf("Failed to create server: %v", err)
	}

	fmt.Printf("Starting SSH server on port %s\n", port)
	if err := s.ListenAndServe(); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
```

**Step 2: Test locally**

```bash
cd "c:\Users\Akhil\PersonalProjects\TUI Personal Website"
go run cmd/server/main.go
```

Expected output: "Generated new SSH host key at: host_key" then "Starting SSH server on port 23231"

**Step 3: Test SSH connection in another terminal**

```bash
ssh localhost -p 23231
```

Expected: "SSH TUI Personal Website - Coming Soon!"

**Step 4: Commit**

```bash
git add cmd/server/main.go host_key
git commit -m "feat: implement minimal Wish SSH server"
```

---

## Phase 3: Frontend Design Document

### Task 3.1: Create Design Document

**Files:**
- Create: `design/landing-screen.md`

**Step 1: Write detailed design doc**

Create `design/landing-screen.md`:
```markdown
# Landing Screen Design

## Layout Specification

### Two-Column Layout
```
┌─────────────────────────────────────────────────────────┐
│  ┌──────────────────┐  ┌─────────────────────────────┐  │
│  │                  │  │                             │  │
│  │                  │  │      ██████╗ ████████╗██████╗│  │
│  │                  │  │      ██╔══██╗╚══██╔══╝██╔══██╗│  │
│  │   PORTRAIT ART   │  │      ██████╔╝   ██║   ██████╔╝│  │
│  │   ~40-50 chars   │  │      ██╔═══╝    ██║   ██╔═══╝ │  │
│  │   wide           │  │      ██║        ██║   ██║     │  │
│  │                  │  │      ╚═╝        ╚═╝   ╚═╝     │  │
│  │                  │  │                             │  │
│  │                  │  │  ★ Software Engineer        │  │
│  │                  │  │  ★ Building elegant tools   │  │
│  │                  │  │                             │  │
│  └──────────────────┘  └─────────────────────────────┘  │
│                                                         │
│  ┌───────────────────────────────────────────────────┐  │
│  │  [Creations]  [Reflections]  [Contacts]           │  │
│  └───────────────────────────────────────────────────┘  │
│                                                         │
│  [← → to select · enter to open · q to quit]            │
└─────────────────────────────────────────────────────────┘
```

## Dimensions

- Portrait column: 50-60% of terminal width
- Bio column: 40-50% of terminal width
- Minimum terminal: 80x24
- Optimal: 120x40 or larger

## Style Rules

### Colors
- Background: Black (#000000)
- Primary text: White (#FFFFFF)
- Accent: Cyan (#00FFFF) for nav selection and highlights
- Muted: Gray (#808080) for secondary text

### Typography
- Title: FIGlet font (standard or slant)
- Body: Terminal monospace
- Nav items: Bold when selected

### Spacing
- 2-3 lines margin on all sides
- 4-6 lines between portrait and nav
- 2 lines gap between sections in bio column

## Portrait Art Specs

- Width: 40-50 characters
- Height: Auto-maintained aspect ratio
- Style: ASCII + Unicode blocks for better detail
- Contrast: High contrast for readability

## Name Header Specs

- Font: FIGlet "standard" or "slant"
- Color: Cyan accent
- Position: Top of bio column
- Width: Fit to column width

## Navigation Specs

- Position: Bottom center
- Items: Creations, Reflections, Contacts
- Style: Boxed or highlighted when selected
- Spacing: 4 spaces between items

## Footer Specs

- Position: Bottom left or center
- Content: `[← → to select · enter to open · q to quit]`
- Style: Muted gray
- Spacing: 1 line above nav
```

**Step 2: Commit**

```bash
git add design/landing-screen.md
git commit -m "docs: add landing screen design specification"
```

---

## Phase 4: Generate Visual Assets

### Task 4.1: Create Portrait Generation Script

**Files:**
- Create: `scripts/generate-portrait.go`

**Step 1: Write portrait generator**

Create `scripts/generate-portrait.go`:
```go
package main

import (
	"image"
	_ "image/jpeg"
	"image/png"
	"os"
	"strings"

	"github.com/disintegration/imaging"
)

// ASCII character set from dark to light
const ascii = " .:-=+*#%@"

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: generate-portrait <input.png> <output.txt>")
		os.Exit(1)
	}

	inputPath := os.Args[1]
	outputPath := os.Args[2]

	// Open image
	file, err := os.Open(inputPath)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	img, err := png.Decode(file)
	if err != nil {
		panic(err)
	}

	// Resize to terminal width (45 chars)
	width := 45
	height := int(float64(img.Bounds().Dy()) / float64(img.Bounds().Dx()) * float64(width) * 0.55)
	resized := imaging.Resize(img, width, height, imaging.Lanczos)

	// Convert to ASCII
	var asciiArt strings.Builder
	for y := 0; y < resized.Bounds().Dy(); y++ {
		for x := 0; x < resized.Bounds().Dx(); x++ {
			pixel := resized.At(x, y)
			r, g, b, _ := pixel.RGBA()
			brightness := (float64(r) + float64(g) + float64(b)) / 3.0 / 65535.0
			charIndex := int(brightness * float64(len(ascii)-1))
			asciiArt.WriteRune(rune(ascii[charIndex]))
		}
		asciiArt.WriteRune('\n')
	}

	// Write to file
	if err := os.WriteFile(outputPath, []byte(asciiArt.String()), 0644); err != nil {
		panic(err)
	}

	fmt.Printf("Portrait generated: %s\n", outputPath)
}
```

**Step 2: Run portrait generation**

```bash
cd "c:\Users\Akhil\PersonalProjects\TUI Personal Website"
go run scripts/generate-portrait.go "assets/source/IMG_3373.png" assets/generated/portrait.txt
```

**Step 3: Commit**

```bash
git add scripts/generate-portrait.go assets/generated/portrait.txt
git commit -m "feat: add portrait ASCII art generation script"
```

---

### Task 4.2: Create FIGlet Title Generator

**Files:**
- Create: `scripts/generate-title.go`

**Step 1: Write FIGlet generator**

Create `scripts/generate-title.go`:
```go
package main

import (
	"fmt"
	"os"

	"github.com/common-noodle/figlet"
)

func main() {
	name := "AKHIL"
	if len(os.Args) > 1 {
		name = os.Args[1]
	}

	// Create FIGlet renderer with standard font
	renderer := figlet.NewRenderer()
	renderer.SetFont(figlet.StandardFont)

	// Generate ASCII art
	asciiArt := renderer.Render(name)

	// Write to file
	outputPath := "assets/generated/title.txt"
	if err := os.WriteFile(outputPath, []byte(asciiArt), 0644); err != nil {
		panic(err)
	}

	fmt.Printf("Title generated: %s\n", outputPath)
}
```

**Step 2: Run title generation**

```bash
cd "c:\Users\Akhil\PersonalProjects\TUI Personal Website"
go run scripts/generate-title.go AKHIL
```

**Step 3: Commit**

```bash
git add scripts/generate-title.go assets/generated/title.txt
git commit -m "feat: add FIGlet title generation script"
```

---

## Phase 5: Screenshot the Design Mock

### Task 5.1: Create Mock Renderer

**Files:**
- Create: `scripts/render-mock.go`

**Step 1: Write mock renderer**

Create `scripts/render-mock.go`:
```go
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

	// Calculate centering
	termWidth := 120
	leftColWidth := 55
	rightColWidth := termWidth - leftColWidth - 5

	// Render two-column layout
	for i := 0; i < len(portraitLines)+8; i++ {
		// Left column: portrait
		if i < len(portraitLines) {
			mock.WriteString(fmt.Sprintf("%-55s", portraitLines[i]))
		} else {
			mock.WriteString(strings.Repeat(" ", 55))
		}

		mock.WriteString("   ") // Gap

		// Right column: title and bio
		if i < len(strings.Split(string(title), "\n")) {
			titleLines := strings.Split(string(title), "\n")
			if i < len(titleLines) {
				// Center title in right column
				titleLine := strings.TrimSpace(titleLines[i])
				padding := (rightColWidth - len(titleLine)) / 2
				if padding > 0 {
					mock.WriteString(strings.Repeat(" ", padding))
				}
				mock.WriteString("\033[36m") // Cyan
				mock.WriteString(titleLine)
				mock.WriteString("\033[0m")  // Reset
			}
		} else if i >= len(strings.Split(string(title), "\n"))+2 && i < len(strings.Split(string(title), "\n"))+2+len(bio) {
			bioIdx := i - (len(strings.Split(string(title), "\n")) + 2)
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
```

**Step 2: Run mock renderer**

```bash
cd "c:\Users\Akhil\PersonalProjects\TUI Personal Website"
go run scripts/render-mock.go
```

**Step 3: Take screenshot**

Manually take a screenshot of the terminal output for reference.

**Step 4: Commit**

```bash
git add scripts/render-mock.go
git commit -m "feat: add design mock renderer"
```

---

## Phase 6: Implement the TUI

### Task 6.1: Create Content Loading

**Files:**
- Create: `internal/content/profile.go`
- Create: `internal/content/creations.go`
- Create: `internal/content/reflections.go`
- Create: `internal/content/contacts.go`

**Step 1: Write profile content loader**

Create `internal/content/profile.go`:
```go
package content

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Profile struct {
	Name    string   `yaml:"name"`
	Tagline string   `yaml:"tagline"`
	Bio     []string `yaml:"bio"`
}

func LoadProfile(path string) (*Profile, error) {
	if path == "" {
		path = "content/profile.yaml"
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read profile: %w", err)
	}

	var profile Profile
	if err := yaml.Unmarshal(data, &profile); err != nil {
		return nil, fmt.Errorf("failed to parse profile: %w", err)
	}

	return &profile, nil
}
```

**Step 2: Write creations content loader**

Create `internal/content/creations.go`:
```go
package content

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Project struct {
	Title       string   `yaml:"title"`
	Description string   `yaml:"description"`
	URL         string   `yaml:"url"`
	Tags        []string `yaml:"tags,omitempty"`
}

type Creations struct {
	Projects []*Project `yaml:"projects"`
}

func LoadCreations(path string) (*Creations, error) {
	if path == "" {
		path = "content/creations.yaml"
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read creations: %w", err)
	}

	var creations Creations
	if err := yaml.Unmarshal(data, &creations); err != nil {
		return nil, fmt.Errorf("failed to parse creations: %w", err)
	}

	return &creations, nil
}
```

**Step 3: Write reflections content loader**

Create `internal/content/reflections.go`:
```go
package content

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Writing struct {
	Title   string `yaml:"title"`
	Date    string `yaml:"date"`
	Excerpt string `yaml:"excerpt"`
	URL     string `yaml:"url"`
}

type Reflections struct {
	Writings []*Writing `yaml:"writings"`
}

func LoadReflections(path string) (*Reflections, error) {
	if path == "" {
		path = "content/reflections.yaml"
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read reflections: %w", err)
	}

	var reflections Reflections
	if err := yaml.Unmarshal(data, &reflections); err != nil {
		return nil, fmt.Errorf("failed to parse reflections: %w", err)
	}

	return &reflections, nil
}
```

**Step 4: Write contacts content loader**

Create `internal/content/contacts.go`:
```go
package content

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type ContactLink struct {
	Label string `yaml:"label"`
	Value string `yaml:"value"`
	URL   string `yaml:"url"`
}

type Contacts struct {
	Links []*ContactLink `yaml:"links"`
}

func LoadContacts(path string) (*Contacts, error) {
	if path == "" {
		path = "content/contacts.yaml"
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read contacts: %w", err)
	}

	var contacts Contacts
	if err := yaml.Unmarshal(data, &contacts); err != nil {
		return nil, fmt.Errorf("failed to parse contacts: %w", err)
	}

	return &contacts, nil
}
```

**Step 5: Commit**

```bash
git add internal/content/
git commit -m "feat: implement YAML content loaders"
```

---

### Task 6.2: Create Main Bubble Tea Application

**Files:**
- Create: `internal/app/app.go`
- Create: `internal/ui/styles.go`
- Create: `internal/ui/landing.go`
- Create: `internal/ui/sections.go`

**Step 1: Write styles**

Create `internal/ui/styles.go`:
```go
package ui

import "github.com/charmbracelet/lipgloss"

var (
	// Colors
	accentColor  = lipgloss.Color("86")  // Cyan
	mutedColor   = lipgloss.Color("245") // Gray
	backgroundColor = lipgloss.Color("black")

	// Styles
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(accentColor).
			MarginBottom(1)

	bioStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("white"))

	navStyle = lipgloss.NewStyle().
			Padding(0, 2)

	navSelectedStyle = lipgloss.NewStyle().
				Padding(0, 2).
				Foreground(backgroundColor).
				Background(accentColor).
				Bold(true)

	footerStyle = lipgloss.NewStyle().
			Foreground(mutedColor).
			MarginTop(1)
)
```

**Step 2: Write landing page model**

Create `internal/ui/landing.go`:
```go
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
			// Return selected section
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
			// Center title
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
```

**Step 3: Write section pages**

Create `internal/ui/sections.go`:
```go
package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type SectionModel struct {
	title   string
	content []string
	width   int
	height  int
	quitting bool
}

func NewCreationsModel(creations interface{}) *SectionModel {
	// TODO: Parse creations and format as strings
	return &SectionModel{
		title: "Creations",
		content: []string{
			"Terminal Portfolio Generator",
			"  A tool that converts personal data into beautiful",
			"  ASCII art portfolios served over SSH.",
			"",
			"CLI Task Manager",
			"  Elegant task management for the terminal",
			"  with vim-like navigation.",
		},
	}
}

func NewReflectionsModel(reflections interface{}) *SectionModel {
	return &SectionModel{
		title: "Reflections",
		content: []string{
			"The Beauty of Constraints (2024-03)",
			"  How terminal UI design teaches us to build",
			"  more focused, intentional software.",
			"",
			"SSH as a Platform (2024-02)",
			"  Why the world's oldest protocol is still",
			"  the best fit for certain experiences.",
		},
	}
}

func NewContactsModel(contacts interface{}) *SectionModel {
	return &SectionModel{
		title: "Contacts",
		content: []string{
			"Email:        hello@example.com",
			"GitHub:       github.com/akhil",
			"LinkedIn:     linkedin.com/in/akhil",
			"Twitter/X:    @akhil",
		},
	}
}

func (m *SectionModel) Init() tea.Cmd {
	return nil
}

func (m *SectionModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc", "backspace":
			m.quitting = true
			return m, tea.Quit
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

	var b strings.Builder

	// Title
	b.WriteString(titleStyle.Render(m.title))
	b.WriteString("\n\n")

	// Content
	for _, line := range m.content {
		b.WriteString(line)
		b.WriteString("\n")
	}

	// Footer
	b.WriteString("\n\n")
	b.WriteString(footerStyle.Render("[esc/backspace to return · q to quit]"))

	return lipgloss.NewStyle().
		Width(m.width).
		Height(m.height).
		Align(lipgloss.Center, lipgloss.Top).
		Render(b.String())
}
```

**Step 4: Write app orchestrator**

Create `internal/app/app.go`:
```go
package app

import (
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/wish"
	"github.com/charmbracelet/wish/bubbletea"
	"ssh-tui-website/internal/content"
	"ssh-tui-website/internal/ui"
)

func BubbleTeaHandler() bubbletea.Handler {
	return func(s ssh.Session) (tea.Model, []tea.ProgramOption) {
		// Load content
		profile, _ := content.LoadProfile("")
		creations, _ := content.LoadCreations("")
		reflections, _ := content.LoadReflections("")
		contacts, _ := content.LoadContacts("")

		// Create initial model
		model := ui.NewLandingModel()

		return model, []tea.ProgramOption{
			tea.WithAltScreen(),
		}
	}
}
```

**Step 5: Update main.go to use Bubble Tea**

Update `cmd/server/main.go`:
```go
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/charmbracelet/wish"
	"github.com/charmbracelet/wish/bubbletea"
	"github.com/charmbracelet/ssh"
	"ssh-tui-website/internal/app"
)

func main() {
	port := "23231"
	if p := os.Getenv("PORT"); p != "" {
		port = p
	}

	// Load or generate SSH host key
	hostKey, err := app.GetHostKey("")
	if err != nil {
		log.Fatalf("Failed to load host key: %v", err)
	}

	// Create Wish server with Bubble Tea
	s, err := wish.NewServer(
		wish.WithAddress(":"+port),
		wish.WithHostKeyPEM(hostKey),
		wish.WithMiddleware(
			bubbletea.Middleware(app.BubbleTeaHandler()),
			func(h ssh.Handler) ssh.Handler {
				return func(s ssh.Session) {
					h(s)
				}
			},
		),
	)
	if err != nil {
		log.Fatalf("Failed to create server: %v", err)
	}

	fmt.Printf("Starting SSH server on port %s\n", port)
	if err := s.ListenAndServe(); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
```

**Step 6: Commit**

```bash
git add internal/ui/ internal/app/app.go cmd/server/main.go
git commit -m "feat: implement Bubble Tea TUI with landing page"
```

---

### Task 6.3: Implement Navigation Between Pages

**Files:**
- Modify: `internal/ui/landing.go`
- Modify: `internal/app/app.go`

**Step 1: Add navigation messages**

Update `internal/ui/landing.go` to emit messages:
```go
type NavigateMsg struct {
	Section string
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
			// Emit navigation message
			section := ""
			switch m.selected {
			case creationsNav:
				section = "creations"
			case reflectionsNav:
				section = "reflections"
			case contactsNav:
				section = "contacts"
			}
			return m, func() tea.Msg {
				return NavigateMsg{Section: section}
			}
		}
	}
	return m, nil
}
```

**Step 2: Update app to handle navigation**

Update `internal/app/app.go`:
```go
package app

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish/bubbletea"
	"ssh-tui-website/internal/content"
	"ssh-tui-website/internal/ui"
)

type NavigateMsg struct {
	Section string
}

type MainModel struct {
	currentView string
	landing     *ui.LandingModel
	creations   *ui.SectionModel
	reflections *ui.SectionModel
	contacts    *ui.SectionModel
}

func (m *MainModel) Init() tea.Cmd {
	return nil
}

func (m *MainModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case NavigateMsg:
		m.currentView = msg.Section
		return m, nil

	case tea.KeyMsg:
		if msg.String() == "esc" || msg.String() == "backspace" {
			if m.currentView != "" {
				m.currentView = ""
				return m, nil
			}
		}
	}

	// Delegate to current view
	switch m.currentView {
	case "creations":
		model, cmd := m.creations.Update(msg)
		m.creations = model.(*ui.SectionModel)
		return m, cmd
	case "reflections":
		model, cmd := m.reflections.Update(msg)
		m.reflections = model.(*ui.SectionModel)
		return m, cmd
	case "contacts":
		model, cmd := m.contacts.Update(msg)
		m.contacts = model.(*ui.SectionModel)
		return m, cmd
	default:
		model, cmd := m.landing.Update(msg)
		m.landing = model.(*ui.LandingModel)
		return m, cmd
	}
}

func (m *MainModel) View() string {
	switch m.currentView {
	case "creations":
		return m.creations.View()
	case "reflections":
		return m.reflections.View()
	case "contacts":
		return m.contacts.View()
	default:
		return m.landing.View()
	}
}

func BubbleTeaHandler() bubbletea.Handler {
	return func(s ssh.Session) (tea.Model, []tea.ProgramOption) {
		// Load content
		creations, _ := content.LoadCreations("")
		reflections, _ := content.LoadReflections("")
		contacts, _ := content.LoadContacts("")

		model := &MainModel{
			landing:     ui.NewLandingModel(),
			creations:   ui.NewCreationsModel(creations),
			reflections: ui.NewReflectionsModel(reflections),
			contacts:    ui.NewContactsModel(contacts),
		}

		return model, []tea.ProgramOption{
			tea.WithAltScreen(),
		}
	}
}
```

**Step 3: Commit**

```bash
git add internal/ui/landing.go internal/app/app.go
git commit -m "feat: implement navigation between pages"
```

---

## Phase 7: Localhost Testing

### Task 7.1: Test SSH Connection

**Files:**
- None (testing only)

**Step 1: Build and run server**

```bash
cd "c:\Users\Akhil\PersonalProjects\TUI Personal Website"
go build -o ssh-tui-website.exe cmd/server/main.go
./ssh-tui-website.exe
```

**Step 2: Test SSH connection**

In another terminal:
```bash
ssh localhost -p 23231
```

Expected: Full TUI loads with portrait, title, navigation

**Step 3: Test navigation**

- Press `←` and `→` to move between nav items
- Press `enter` to open a section
- Press `esc` to return to landing
- Press `q` to quit

**Step 4: Test terminal resize**

Resize terminal window and verify layout adapts

**Step 5: Verify no shell access**

Try running commands - should not work

**Step 6: Document results**

Create test notes in `docs/local-testing.md`

**Step 7: Commit if fixes needed**

```bash
# Fix any issues found during testing
git add -A
git commit -m "fix: address issues found during local testing"
```

---

## Phase 8: Deployment to Fly.io

### Task 8.1: Create Dockerfile

**Files:**
- Create: `Dockerfile`

**Step 1: Write Dockerfile**

Create `Dockerfile`:
```dockerfile
# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Install dependencies
RUN apk add --no-cache git gcc musl-dev

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o ssh-tui-website cmd/server/main.go

# Runtime stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/ssh-tui-website .

# Copy assets
COPY assets ./assets
COPY content ./content

# Create directory for host key
RUN mkdir -p /data

# Expose SSH port
EXPOSE 22

# Set environment
ENV PORT=22

# Run application
CMD ["./ssh-tui-website"]
```

**Step 2: Commit**

```bash
git add Dockerfile
git commit -m "feat: add Dockerfile for deployment"
```

---

### Task 8.2: Create Fly.io Configuration

**Files:**
- Create: `fly.toml`

**Step 1: Write fly.toml**

Create `fly.toml`:
```toml
app = "ssh-tui-website"
primary_region = "sjc"

[build]
  dockerfile = "Dockerfile"

[env]
  PORT = "22"

[[services]]
  protocol = "tcp"
  internal_port = 22

  [[services.ports]]
    port = 22
  [[services.ports]]
    port = 2222

[mounts]
  source = "ssh_host_key"
  destination = "/data"
```

**Step 2: Commit**

```bash
git add fly.toml
git commit -m "feat: add Fly.io configuration"
```

---

### Task 8.3: Deploy to Fly.io

**Files:**
- None (deployment)

**Step 1: Install Fly CLI**

```bash
curl -L https://fly.io/install.sh | sh
```

**Step 2: Authenticate with Fly**

```bash
fly auth login
```

**Step 3: Launch app**

```bash
cd "c:\Users\Akhil\PersonalProjects\TUI Personal Website"
fly launch
```

**Step 4: Deploy**

```bash
fly deploy
```

**Step 5: Test SSH connection**

```bash
fly ssh console --select personal-website
# From another terminal:
ssh <app-name>.fly.dev
```

**Step 6: Create volume for persistent host key**

```bash
fly volumes create ssh_host_key --region sjc --size 1GB
```

**Step 7: Redeploy with volume**

```bash
fly deploy
```

**Step 8: Commit deployment docs**

Create `docs/deployment.md`:
```markdown
# Deployment Guide

## Fly.io Deployment

### Setup

1. Install Fly CLI
2. Authenticate: `fly auth login`
3. Create volume: `fly volumes create ssh_host_key --region sjc --size 1GB`

### Deploy

```bash
fly deploy
```

### Connect

```bash
ssh ssh-tui-website.fly.dev
```

### Custom Domain

1. Add DNS record: `ssh.example.com` CNAME → `<app-name>.fly.dev`
2. Update Fly app to listen on port 22
```

**Step 9: Commit**

```bash
git add docs/deployment.md
git commit -m "docs: add deployment guide"
```

---

## Phase 9: Connect Custom Domain

### Task 9.1: Configure Custom Domain

**Files:**
- None (DNS configuration)

**Step 1: Reserve domain on Fly.io**

```bash
fly certs create ssh.example.com
```

**Step 2: Add DNS record**

Add CNAME record:
```
ssh.example.com → <app-name>.fly.dev
```

**Step 3: Verify DNS**

```bash
dig ssh.example.com
```

**Step 4: Test SSH connection**

```bash
ssh ssh.example.com
```

**Step 5: Update documentation**

Update `docs/deployment.md` with custom domain instructions

**Step 6: Commit**

```bash
git add docs/deployment.md
git commit -m "docs: add custom domain configuration"
```

---

## Phase 10: Final Polish

### Task 10.1: Create README

**Files:**
- Create: `README.md`

**Step 1: Write comprehensive README**

Create `README.md`:
```markdown
# SSH TUI Personal Website

A terminal-based personal website accessible via SSH.

## Features

- 🎨 Beautiful ASCII art portrait
- ✨ FIGlet-styled name header
- 📱 Navigate: Creations, Reflections, Contacts
- 🔒 No shell access - read-only TUI
- 🚀 Deployed on Fly.io

## Quick Start

### Local Development

1. Clone repository
2. Install dependencies: `go mod download`
3. Generate assets:
   ```bash
   go run scripts/generate-portrait.go assets/source/IMG_3373.png assets/generated/portrait.txt
   go run scripts/generate-title.go AKHIL
   ```
4. Run server:
   ```bash
   go run cmd/server/main.go
   ```
5. Connect:
   ```bash
   ssh localhost -p 23231
   ```

## Customization

### Change Portrait

Replace `assets/source/IMG_3373.png` with your photo and regenerate:
```bash
go run scripts/generate-portrait.go assets/source/YOUR_PHOTO.png assets/generated/portrait.txt
```

### Change Content

Edit YAML files in `content/`:
- `profile.yaml` - Name, tagline, bio
- `creations.yaml` - Projects
- `reflections.yaml` - Writings
- `contacts.yaml` - Social links

### Change Name

Edit `content/profile.yaml` and regenerate title:
```bash
go run scripts/generate-title.go "YOUR_NAME"
```

## Deployment

See [docs/deployment.md](docs/deployment.md) for detailed deployment instructions.

## Tech Stack

- Go
- Charmbracelet Wish (SSH server)
- Bubble Tea (TUI framework)
- Lip Gloss (Styling)
- Fly.io (Hosting)

## License

MIT
```

**Step 2: Commit**

```bash
git add README.md
git commit -m "docs: add comprehensive README"
```

---

### Task 10.2: Final Testing and Refinement

**Files:**
- All (refinement)

**Step 1: Test all features**

- [ ] SSH connection works
- [ ] Portrait displays correctly
- [ ] Title displays correctly
- [ ] Navigation works
- [ ] All sections accessible
- [ ] Resize works
- [ ] Quit works
- [ ] No shell access
- [ ] Host key persists

**Step 2: Make refinements**

Fix any issues found during testing

**Step 3: Update documentation**

Ensure all docs are accurate and complete

**Step 4: Final commit**

```bash
git add -A
git commit -m "chore: final polish and refinements"
```

**Step 5: Tag release**

```bash
git tag -a v1.0.0 -m "Initial release"
git push origin main --tags
```

---

## Verification Checklist

Before considering the project complete, verify:

- [ ] Local SSH connection works: `ssh localhost -p 23231`
- [ ] Portrait renders beautifully
- [ ] "AKHIL" displays as FIGlet text
- [ ] All navigation works (← → enter esc q)
- [ ] All sections show placeholder content
- [ ] Terminal resize handled gracefully
- [ ] No shell access possible
- [ ] Deployed on Fly.io
- [ ] Custom domain works (if configured)
- [ ] Host key persists across redeploys
- [ ] Content editable via YAML
- [ ] Experience matches design reference
- [ ] README is comprehensive
- [ ] Deployment docs are accurate

---

## Next Steps (Post-MVP)

1. Add OSC 8 clickable hyperlinks
2. Implement animated intro
3. Add theme switching
4. Create multiple portrait modes
5. Add analytics (connection counting)
6. Implement multi-language support
