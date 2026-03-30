# Dual-mode terminal personal website

This project runs in two modes at the same time:

- an HTTPS website with a browser-native terminal look
- an SSH-accessible Bubble Tea / Wish TUI for terminal visitors

Both views use the same content and visual identity: the ANSI portrait, ASCII `AKHIL` title, orange/green terminal palette, and text-first layout.

## Run locally

From the repository root:

```bash
go run ./cmd/server
```

This starts:

- website: `http://localhost:8080`
- terminal TUI: `ssh -p 2222 localhost`

You can change the ports with environment variables:

```bash
PORT=8080
SSH_PORT=2222
go run ./cmd/server
```

## IPv6 experimental path on Fly

The Fly app is configured to advertise the free `ssh-akhil-website.fly.dev` hostname for terminal access.

Current experimental SSH command:

```bash
ssh -6 ssh-akhil-website.fly.dev
```

Important:

- this uses IPv6 and is meant for testing on friends' laptops
- it will only work on networks with end-to-end IPv6
- if a friend can open the website but `ssh -6 ...` fails, that usually means their network does not support IPv6 SSH connectivity well enough

To verify DNS after deploy:

```powershell
Resolve-DnsName -Type AAAA ssh-akhil-website.fly.dev
```

## Verify locally

```bash
go test ./...
go build ./cmd/server
```

Then check:

- browser tabs and keyboard navigation on the website
- `ssh -p 2222 localhost` opens the TUI

## Deploy on Fly.io

The checked-in [`fly.toml`](./fly.toml) exposes:

- HTTPS on port `8080`
- TCP SSH service on internal port `2222`, mapped to public port `22`
- the existing Fly volume at `/data` so the SSH host key stays stable across deploys

The app also has a dedicated public IPv6 allocated for the SSH experiment. The web side remains broadly accessible through the Fly hostname, while the SSH side is IPv6-first and experimental.

## Deploy from Git (e.g. Coolify)

Coolify should build from the repo root using the **Dockerfile**. These paths must be present in the repository (not gitignored):

| Path | Why |
|------|-----|
| `Dockerfile`, `go.mod`, `go.sum` | Image build |
| `cmd/server/` | Entry binary |
| `internal/` | App + web + UI |
| `content/*.yaml` | Site copy |
| `assets/generated/*.txt` | Portrait + FIGlet title (required at runtime) |

Set environment variables in Coolify as needed, for example `PORT` (HTTP, default `8080`), `SSH_PORT` (default `2222`), and optionally `SSH_HOST_KEY_PATH` if you mount a persistent key. Map container ports **8080** (web) and **SSH** (e.g. **2222** or **22** depending on how you publish SSH).

Do **not** commit `host_key`, `.env`, or `*.exe`; the image builds its own binary.

## Content sources

- `content/profile.yaml`
- `content/creations.yaml`
- `content/contacts.yaml`
- `assets/generated/portrait.txt`
- `assets/generated/title.txt`
