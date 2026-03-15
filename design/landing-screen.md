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
- **Animated stars twinkling around the name** - Small ★ characters that appear/disappear randomly near the title to create a shimmering effect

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
