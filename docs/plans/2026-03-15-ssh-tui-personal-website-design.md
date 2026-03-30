# SSH TUI Personal Website - Design Document

**Date**: 2026-03-15
**Author**: Claude
**Status**: Approved

## Overview

An SSH-accessible terminal personal website that visitors access via `ssh ssh.<domain>.com`. The experience is a read-only TUI portfolio, not a real shell, designed to feel personal, memorable, and terminal-native.

## Architecture

### Technology Stack

- **Language**: Go 1.21+
- **SSH Server**: Charmbracelet Wish
- **TUI Framework**: Bubble Tea
- **Styling**: Lip Gloss
- **Portrait Generation**: ASCII art conversion (custom or library)
- **Title Generation**: FIGlet font rendering
- **Deployment**: Fly.io
- **Domain**: Custom DNS for `ssh.<domain>`

### Why This Stack

Go + Wish + Bubble Tea is the cleanest approach for SSH-delivered TUI applications:
- Wish handles SSH connection management elegantly
- Bubble Tea provides robust Elm-style architecture for TUIs
- Lip Gloss offers sophisticated terminal styling
- Excellent deployment story on Fly.io
- Persistent SSH host key support

## System Architecture

### High-Level Flow

```
User SSH Connection
    ↓
Wish SSH Server (listens on port 22)
    ↓
Bubble Tea App (per-connection session)
    ↓
TUI Rendering (Lip Gloss styling)
    ↓
Content (YAML config files)
```

### Security Model

- **No shell access**: Wish serves only the Bubble Tea app
- **No command execution**: Users cannot run commands
- **No filesystem exposure**: Content is loaded from config, not user-accessible
- **Session isolation**: Each SSH connection is an independent Bubble Tea session
- **Persistent host key**: SSH host key stored in mounted volume on Fly.io

## Visual Design

### Layout Structure

**Landing Page** (primary view):
```
┌────────────────────────────────────────────────────────────┐
│                                                            │
│  ┌──────────────────┐  ┌──────────────────────────────┐  │
│  │                  │  │         ★ FIGLET TITLE ★       │  │
│  │                  │  │                               │  │
│  │   PORTRAIT ART   │  │         Bio paragraph 1        │  │
│  │   (ASCII/Unicode)│  │         Bio paragraph 2        │  │
│  │                  │  │         Bio paragraph 3        │  │
│  │                  │  │                               │  │
│  │                  │  │         Decorative ★ glyphs    │  │
│  └──────────────────┘  └──────────────────────────────┘  │
│                                                            │
│  ┌────────────────────────────────────────────────────┐  │
│  │  [Creations]  [Reflections]  [Contacts]            │  │
│  └────────────────────────────────────────────────────┘  │
│                                                            │
│  [← → to select · enter to open · q to quit]              │
└────────────────────────────────────────────────────────────┘
```

**Section Pages** (Creations/Reflections/Contacts):
- List view with selectable items
- Back navigation (esc/backspace)
- Footer help text

### Color Scheme

- **Background**: Black/very dark (`#0a0a0a` or terminal default)
- **Primary text**: White/light gray
- **Accent**: Cyan (`#00ffff` or terminal cyan)
- **Muted text**: Gray for secondary information
- **Selected nav**: Inverse (cyan background, black text)

### Typography

- **Title**: Large FIGlet ASCII art font (standard or slant)
- **Body**: Terminal default monospace
- **Nav items**: Bold when selected

## Component Architecture

### Bubble Tea Models

```
MainModel (root)
├── LandingModel (default view)
│   ├── PortraitView (left column)
│   └── BioView (right column)
│       └── NavModel (bottom navigation)
├── CreationsModel (section page)
├── ReflectionsModel (section page)
└── ContactsModel (section page)
```

### State Management

- **Current view**: Track which model is active
- **Selected nav item**: Track navigation cursor
- **Terminal dimensions**: Handle resize events
- **Content**: Loaded once at startup, cached in model

## Content Structure

### YAML Configuration Files

**`content/profile.yaml`**
```yaml
name: "AKHIL"
tagline: "Building elegant software experiences"
bio:
  - "Software engineer crafting thoughtful interfaces and systems."
  - "Currently focused on developer tools and terminal-native experiences."
  - "Believes in the power of constraints to spark creativity."
```

**`content/creations.yaml`**
```yaml
projects:
  - title: "Project One"
    description: "A brief description of what this project does and why it matters."
    url: "https://github.com/username/project"
    tags: ["go", "cli"]
  # ... 3-4 placeholder projects
```

**`content/reflections.yaml`**
```yaml
writings:
  - title: "Essay Title"
    date: "2024-01"
    excerpt: "A brief excerpt that gives readers a taste of what to expect."
    url: "https://blog.example.com/essay"
  # ... 3-4 placeholder writings
```

**`content/contacts.yaml`**
```yaml
links:
  - label: "Email"
    value: "hello@example.com"
    url: "mailto:hello@example.com"
  - label: "GitHub"
    value: "github.com/username"
    url: "https://github.com/username"
  - label: "LinkedIn"
    value: "linkedin.com/in/username"
    url: "https://linkedin.com/in/username"
  # ... additional social links
```

## Asset Generation

### Portrait Art

**Input**: `IMG_3373.png` (source photo)
**Process**:
1. Resize/crop to appropriate aspect ratio for terminal
2. Convert to grayscale
3. Map pixels to ASCII/Unicode characters based on density
4. Optimize for terminal display (contrast, width)
5. Save as text asset in `assets/generated/portrait.txt`

**Output**: Text file with ASCII/Unicode art

### FIGlet Title

**Input**: String "AKHIL"
**Process**:
1. Use FIGlet library with chosen font (standard or slant)
2. Generate ASCII art text
3. Save as text asset in `assets/generated/title.txt`

**Output**: Text file with FIGlet-rendered name

## User Interaction

### Keyboard Controls

- **← →**: Navigate between nav items
- **Enter**: Open selected section
- **Esc / Backspace**: Return to previous screen
- **q**: Quit session (close SSH connection)
- **Vim-style (optional)**: h/l for navigation

### Navigation Flow

```
Landing Page
    ↓ (enter on nav item)
Section Page (Creations/Reflections/Contacts)
    ↓ (esc/backspace)
Landing Page
    ↓ (q)
Session Termination
```

## Error Handling

### Terminal Size

- **Minimum size**: 80x24 characters
- **Too small**: Show error message and wait for resize
- **Resize**: Gracefully redraw current view

### Content Loading

- **Missing config**: Use hardcoded defaults
- **Invalid YAML**: Log error, use defaults
- **Missing assets**: Generate at startup if possible, otherwise fallback

### SSH Connection

- **Authentication**: Anonymous (no password) for public access
- **Connection timeout**: Clean session termination
- **Unexpected disconnect**: Clean logout, no errors in server logs

## Performance Considerations

### Optimization Strategies

1. **Precompute assets**: Portrait and title generated once, not per session
2. **Lazy rendering**: Only redraw on state changes
3. **Content caching**: Load YAML once at app startup
4. **Minimal allocations**: Reuse strings, avoid allocations in render loop
5. **Efficient layouts**: Use Lip Gloss's layout caching

### Concurrency

- Each SSH connection spawns a separate Bubble Tea session
- Shared read-only content (no locks needed)
- Host key loaded once at server startup

## Deployment Architecture

### Fly.io Configuration

**Services**:
- SSH service on port 22
- TCP passthrough for SSH protocol

**Volumes**:
- Persistent volume for SSH host key (`/data/host_key`)
- Mounted on all deployments for stable fingerprint

**Environment Variables**:
- `PORT`: SSH listening port
- `HOST_KEY_PATH`: Path to persistent host key

**Scaling**:
- Start with 1x VM (512MB RAM)
- Horizontal scaling for concurrent connections

### Domain Configuration

**DNS Records**:
- `ssh.example.com` CNAME → Fly.io app
- SSH runs on standard port 22

**SSL/TLS**:
- Not needed for SSH (uses its own encryption)
- Let's Encrypt not required

## Success Criteria

The MVP is complete when:
1. ✓ SSH connection immediately shows TUI (no shell)
2. ✓ Portrait renders beautifully on left side
3. ✓ "AKHIL" displays as large FIGlet text
4. ✓ Nav items (Creations, Reflections, Contacts) are selectable
5. ✓ Section pages show placeholder content
6. ✓ Keyboard controls work smoothly
7. ✓ Resizing terminal doesn't break layout
8. ✓ `q` cleanly terminates session
9. ✓ Deployed on Fly.io and reachable via SSH
10. ✓ Host key fingerprint stable across redeploys
11. ✓ Content editable via YAML files
12. ✓ Experience matches design reference

## Future Enhancements (Post-MVP)

- OSC 8 clickable hyperlinks
- Animated intro sequence
- Theme switching (light/dark/color schemes)
- Multiple portrait modes (ASCII/Unicode/Braille)
- Terminal sound effects
- Hidden easter eggs
- Downloadable resume page
- Command palette
- Analytics (connection counting)
- Multi-language support
