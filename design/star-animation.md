# Star Animation Design

## Effect Description
Animated ASCII stars (★) that appear and disappear around the FIGlet name header to create a shimmering/twinkling effect.

## Technical Implementation

### Bubble Tea Pattern
```go
type Star struct {
    X, Y     int
    Visible  bool
    Alpha    float64  // 0.0 to 1.0 for fade effect
}

type StarModel struct {
    // ... existing fields
    Stars    []*Star
    Tick     time.Time
}
```

### Animation Logic
1. **TickMsg** every 100-200ms to update animation
2. **Randomly spawn** 1-2 new stars per tick around the title
3. **Fade in/out** stars over 2-3 seconds
4. **Position** stars in the area surrounding the FIGlet title
5. **Remove** stars when fully faded (Alpha = 0)

### Star Placement Zone
```
┌─────────────────────────────────┐
│                                 │
│    ★    ██████╗    ★           │
│      ██████╔╝                   │
│  ★  ██╔═══╝       ★             │
│      ██║                       │
│  ★      ╚═╝   ★               │
│                                 │
└─────────────────────────────────┘
```

### Rendering
```go
func (m StarModel) View() string {
    // Render title
    // Render stars with:
    //   - Bright colors (cyan/yellow)
    //   - Dimming based on Alpha
    //   - Z-order: stars behind title text
}
```

### Performance
- Limit to 10-15 active stars max
- Reuse star structs (object pool)
- Update on TickMsg, not every frame
