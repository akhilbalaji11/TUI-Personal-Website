# PRD: SSH-Based Terminal Personal Website

## 1. Project Overview

Build a personal website that users access through SSH instead of a browser-first UI. The experience should feel like “logging into a terminal-native world” rather than visiting a standard portfolio site.

The core interaction is:

```bash
ssh ssh.<your-domain>.com
```

On connect, the user should immediately enter a read-only terminal UI (TUI) experience that looks and feels like the reference you shared:

- left half: a large portrait rendered as terminal art
- right half: a stylized ASCII/FIGlet version of the site owner’s name
- supporting bio text under the header
- decorative stars / terminal glyphs
- bottom navigation for sections like `Creations`, `Reflections`, and `Contacts`
- footer instructions such as `[← → to select · enter to open · q to quit]`

This is **not** a real shell. It is an SSH-delivered interactive portfolio.

---

## 2. Goal

Create an MVP that:

1. can be accessed publicly over SSH
2. launches directly into a polished TUI landing page
3. visually resembles the reference design
4. lets visitors navigate a small set of portfolio sections
5. works locally first, then deploys to Fly.io
6. supports a custom domain via DNS so visitors can use `ssh ssh.<domain>`

---

## 3. Product Vision

The product should feel:

- personal
- memorable
- terminal-native
- artistic / internet-native
- clean, minimal, and slightly playful

It should communicate technical creativity and taste, while still being simple enough to build and maintain.

---

## 4. Primary User Story

As a visitor, I want to SSH into someone’s website and immediately see a beautiful terminal interface that introduces who they are, what they make, what they write, and how to contact them.

As the site owner, I want a codebase that is easy to customize with my own image, name, bio, links, projects, reflections, and domain.

---

## 5. Non-Goals

For the first version, do **not** build:

- a real shell environment
- full blog CMS tooling
- authentication / user accounts
- analytics dashboards
- multi-page browser app parity
- complex animations that slow rendering
- editable admin panel

This should be a focused SSH portfolio experience.

---

## 6. Recommended Technical Stack

Use an opinionated stack that is well suited to SSH-native TUIs:

- **Language:** Go
- **SSH server:** Charmbracelet Wish
- **TUI framework:** Bubble Tea
- **Styling/layout:** Lip Gloss
- **ASCII/FIGlet title generation:** FIGlet font support (build-time or startup-generated)
- **Portrait generation:** image-to-ASCII / Unicode art conversion pipeline
- **Deployment:** Fly.io
- **Domain routing:** DNS records for `ssh.<domain>`

### Why this stack

Go + Wish + Bubble Tea is the cleanest path for building an SSH-delivered TUI app that feels native, is easy to deploy, and supports session-based rendering per visitor.

---

## 7. Core Product Requirements

### 7.1 SSH Access

The product must:

- allow users to connect with a command like `ssh ssh.<domain>`
- start the TUI immediately after connection
- avoid exposing a real shell
- treat each SSH connection as a session for the portfolio app only
- use a persistent SSH host key so the fingerprint stays stable across deploys

### 7.2 Landing Screen

The initial screen must include:

- a large terminal-art portrait on the left
- a stylized ASCII/FIGlet rendering of the owner’s name on the right
- short bio paragraphs below the title
- subtle decorative terminal glyphs or stars
- bottom nav items like:
  - `Creations`
  - `Reflections`
  - `Contacts`
- a footer help row showing keyboard controls

### 7.3 Navigation

The MVP must support:

- left/right arrow keys to move between nav items
- enter to open a selected section
- `q` to quit the session
- `esc` or `backspace` to return to the previous screen
- clean rendering on redraw / resize

Optional but nice:

- Vim-style keybindings (`h`, `l`, `j`, `k`)
- clickable terminal hyperlinks where supported

### 7.4 Section Pages

Build these sections as simple interactive pages:

#### Creations
A list of projects with:
- title
- 1-line or 2-line description
- URL or terminal hyperlink

#### Reflections
A list of essays / notes / posts with:
- title
- date or year
- short excerpt
- URL or terminal hyperlink

#### Contacts
A simple contact page with:
- email
- GitHub
- LinkedIn
- X / Instagram / personal links as configured

### 7.5 Responsive Terminal Behavior

The UI must:

- render well on common terminal sizes
- respond to window resize events
- have a fallback layout for smaller terminals
- show a graceful message if the terminal is too small

### 7.6 Content Configurability

The site content should be editable without changing core UI logic.

Store content in config/data files, for example:

- `content/profile.yaml`
- `content/creations.yaml`
- `content/reflections.yaml`
- `content/contacts.yaml`

At minimum, the owner should be able to update:

- display name
- tagline / bio
- nav labels
- links
- project list
- writing list
- contact links
- portrait source image

---

## 8. Visual Design Requirements

The look should closely follow the reference you shared.

### 8.1 Layout

Use a two-column landing screen:

- **Left column (~50–60%)**: portrait rendered in terminal art
- **Right column (~40–50%)**: name header, bio, navigation, decorative glyphs

### 8.2 Style

- black / very dark background
- monochrome terminal base with one accent color (cyan / blue is a good default)
- retro-computing + modern internet aesthetic
- generous whitespace where possible
- clean alignment and visually intentional spacing

### 8.3 Portrait Art

The portrait should be generated from a real photo, then converted into terminal-friendly art.

Important note:
- it does **not** need to be strict 7-bit ASCII only
- Unicode density characters / Braille / block elements are acceptable if they look better in terminals
- the output should be deterministic and committed as a generated asset so the layout is stable

### 8.4 Name Header

The owner’s name should be rendered using a FIGlet-like ASCII font.

Requirements:
- use a font that feels sharp, modern, and terminal-friendly
- apply accent color to the title if supported by the terminal
- keep fallback behavior clean in monochrome terminals

### 8.5 Footer Help Text

The footer should mirror the reference vibe, for example:

```text
[← → to select · enter to open · q to quit]
```

---

## 9. Content Requirements

Use placeholder content initially, but structure it so the owner can easily swap in real copy.

### 9.1 Profile Content

Include:

- short intro sentence
- current role / what they are building
- short background paragraph
- short worldview / creative positioning paragraph

### 9.2 Navigation Labels

Default labels:

- `Creations`
- `Reflections`
- `Contacts`

### 9.3 Project Entries

Each project should support:

- `title`
- `description`
- `url`
- optional `tags`

### 9.4 Reflection Entries

Each reflection should support:

- `title`
- `date`
- `excerpt`
- `url`

### 9.5 Contact Entries

Each contact method should support:

- `label`
- `value`
- `url` if applicable

---

## 10. Security and Session Requirements

Because this runs over SSH, the app must be intentionally locked down.

Requirements:

- no shell access
- no command execution by visitors
- no filesystem exposure
- no interactive login beyond entering the TUI session
- session should terminate cleanly on quit / disconnect
- host key must persist across restarts / deploys

For the public experience, prefer anonymous or frictionless SSH access if feasible in the chosen implementation.

---

## 11. Performance Requirements

- landing page should render quickly on connect
- precompute heavy assets when possible
- avoid regenerating portrait art on every session
- avoid layout jitter after initial render
- support multiple lightweight concurrent sessions

---

## 12. Repo Structure

A clean suggested structure:

```text
/cmd/server                 # app entrypoint
/internal/app               # session/app orchestration
/internal/ui                # Bubble Tea models/views
/internal/content           # content loading/parsing
/internal/assets            # asset loading/helpers
/assets/source              # original headshot / source assets
/assets/generated           # generated portrait + header assets
/content                    # yaml/json content files
/scripts                    # helper scripts for asset generation
/design                     # design docs / mockups
Dockerfile
fly.toml
README.md
```

---

## 13. Build Sequence (Very Important)

The implementation should follow this exact sequence so the coding model can build the project clearly and in order.

### Phase 1 — Codebase Setup

Create the initial project scaffold.

Tasks:

1. initialize the Go project / module
2. install and configure all dependencies
3. create the recommended folder structure
4. wire up a minimal SSH server entrypoint
5. create a minimal Bubble Tea app that renders a placeholder screen
6. add content/config files with placeholder values
7. add Dockerfile and Fly.io config placeholders

### Phase 2 — SSH Host Key Setup

Create the SSH foundation early.

Tasks:

1. generate an SSH host key for the server
2. make host key loading deterministic and persistent
3. ensure local dev and production can both load the host key
4. document how the key is stored for deploys so fingerprints remain stable

Expected outcome:
- the app can be reached over SSH locally
- the host key is not regenerated every run unless explicitly intended

### Phase 3 — Frontend Design Document

Before fully implementing the UI, create a design document that mirrors the reference.

Tasks:

1. create a design doc in `/design/landing-screen.md`
2. describe the landing screen layout in detail
3. specify the exact two-column structure
4. define spacing rules, footer placement, and nav placement
5. document colors / styling intent for terminals
6. define the portrait treatment and name-header treatment
7. include a rough ASCII wireframe of the page

This design doc should act as the implementation blueprint.

### Phase 4 — Generate Visual Assets

Create the assets needed for the landing screen.

Tasks:

1. take a source portrait image from `/assets/source`
2. generate terminal art from the image using a suitable converter
3. tune width / contrast / crop for terminal readability
4. save the chosen output as a generated asset in `/assets/generated`
5. generate the owner’s name in a FIGlet-style font
6. save or codify the chosen title output / font settings

Important:
- optimize for terminal beauty, not algorithmic purity
- prefer the generated output that looks best in a real terminal

### Phase 5 — Screenshot the Design Mock

This is a key part of the process you described and should be explicitly preserved.

Tasks:

1. assemble the landing-screen mock using the generated portrait and FIGlet title
2. render the mock locally in the terminal
3. capture a screenshot of the mock
4. use that screenshot as the visual target for implementation refinement

This phase exists so the coding model has a concrete reference target, rather than styling the UI abstractly.

### Phase 6 — Implement the TUI to Match the Mock

Use the design doc + screenshot as the target and build the real interface.

Tasks:

1. implement the landing page layout in Bubble Tea
2. render the portrait on the left and text panel on the right
3. style the title, body copy, nav, and footer
4. add selection state for nav items
5. add keyboard navigation and page transitions
6. implement section pages for Creations, Reflections, Contacts
7. handle terminal resize and redraw cleanly
8. ensure the UI is visually close to the approved mock

### Phase 7 — Localhost Testing

Test locally before deploying.

Tasks:

1. run the SSH app on localhost
2. connect via SSH from another terminal
3. verify the landing page renders correctly
4. verify keyboard navigation works
5. verify resizing works
6. test multiple terminal sizes
7. test quitting and reconnecting
8. verify there is no shell exposure

Expected local command shape:

```bash
ssh localhost -p <local-port>
```

### Phase 8 — Deployment to Fly.io

Once localhost works, deploy the app.

Tasks:

1. finalize Dockerfile
2. finalize `fly.toml`
3. configure the app to run as a TCP/SSH service
4. deploy to Fly.io
5. ensure host key persistence is handled correctly in deployment
6. verify the deployed app is reachable over SSH

### Phase 9 — Connect Custom Domain via DNS

After deployment, map the SSH service to the owner’s domain.

Tasks:

1. create a subdomain such as `ssh.<domain>.com`
2. point DNS to the deployed service per Fly.io networking requirements
3. verify the subdomain resolves correctly
4. verify the final experience works with:

```bash
ssh ssh.<domain>.com
```

### Phase 10 — Final Polish

After end-to-end deployment works, do a final polish pass.

Tasks:

1. refine spacing and alignment
2. tweak portrait dimensions if needed
3. improve copy wrapping
4. improve small-terminal fallback behavior
5. add README instructions for setup, local run, deploy, and content editing
6. verify the final experience feels elegant and intentional

---

## 14. Functional Acceptance Criteria

The MVP is complete when all of the following are true:

1. a user can connect locally over SSH and see the app immediately
2. the landing page visually resembles the shared reference
3. the left side contains a portrait rendered as terminal art
4. the right side contains a FIGlet-style name header and bio text
5. the bottom nav supports selection and opening sections
6. users can access `Creations`, `Reflections`, and `Contacts`
7. users can quit cleanly with `q`
8. no real shell is exposed
9. the app runs on Fly.io
10. the app is reachable from a custom SSH subdomain
11. the host key remains stable across redeploys
12. content can be edited through config/content files

---

## 15. Nice-to-Have Features After MVP

These should only happen after the base version works.

- OSC 8 clickable hyperlinks in supported terminals
- animated intro / soft type-in effect
- theme switching
- alternate portrait modes
- terminal sound / bell effects (very optional)
- hidden easter eggs
- downloadable resume page
- command palette / shortcut help modal

---

## 16. Deliverables

The coding model should produce:

1. working Go code for the SSH-delivered TUI
2. content/config files with placeholders
3. portrait generation helper script(s)
4. FIGlet title integration
5. design doc in `/design`
6. Dockerfile
7. `fly.toml`
8. README with:
   - local setup
   - dependency install
   - host key generation
   - local testing steps
   - Fly.io deployment steps
   - DNS hookup steps
   - how to replace content and portrait assets

---

## 17. Implementation Notes for the Coding Model

Use this as an opinionated build brief:

- Be proactive and implement the full MVP end-to-end.
- Do not build a browser portfolio first; this is SSH-first.
- Do not expose a shell.
- Use Go + Wish + Bubble Tea + Lip Gloss unless blocked.
- Precompute the portrait art instead of generating it on every session.
- Make the visual result match the attached reference as closely as practical in a real terminal.
- Build the project in the exact sequence described above.
- Include clean defaults and placeholder content so the owner can customize later.
- Make the codebase production-minded enough to deploy on Fly.io without major rework.

---

## 18. Suggested Starter Prompt for a Vibe Coding Model

```text
Build an SSH-based terminal personal website according to the attached PRD.

Use Go with Wish, Bubble Tea, and Lip Gloss. The experience should be SSH-first, not browser-first. Users should be able to access it with a command like `ssh ssh.<domain>.com` and immediately enter a read-only TUI portfolio. Do not expose a real shell.

Follow the PRD sequence exactly:
1. codebase setup
2. dependency install
3. SSH host key generation and persistence
4. design doc creation
5. portrait ASCII/Unicode art generation
6. FIGlet title generation
7. screenshot-driven visual refinement
8. TUI implementation
9. localhost testing
10. Fly.io deployment setup
11. DNS/domain hookup
12. final polish

The landing page should match the attached visual reference: left-side portrait art, right-side FIGlet name header, bio copy, decorative stars/glyphs, bottom nav for Creations / Reflections / Contacts, and footer instructions.

Produce the codebase, design docs, scripts, Dockerfile, fly.toml, and README.
```
