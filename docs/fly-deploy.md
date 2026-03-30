# Deploy the dual-mode site on Fly.io

This app starts both:

- an HTTPS website on port `8080`
- an SSH TUI on port `2222`

## Local check

```bash
go run ./cmd/server
```

Open `http://localhost:8080` and test the terminal UI with:

```bash
ssh -p 2222 localhost
```

## Fly deploy

From the repository root:

```bash
fly deploy
```

The checked-in `fly.toml` contains:

- an `http_service` for the website
- a `tcp` service exposing public port `22` to internal port `2222`
- environment variables that surface the experimental SSH command on the website
- the existing `/data` volume mount so the SSH host key persists

## IPv6 experimental terminal access

As of March 24, 2026, the Fly app has a dedicated public IPv6 allocated:

```text
2a09:8280:1::e6:9597:0
```

The intended experimental command is:

```bash
ssh -6 ssh-akhil-website.fly.dev
```

To confirm the AAAA record has propagated:

```powershell
Resolve-DnsName -Type AAAA ssh-akhil-website.fly.dev
```

If that returns no AAAA record yet, wait for DNS propagation and try again.

## Important networking note

The HTTPS site is the broad-compatibility path. The SSH path is explicitly experimental:

- if a friend's network supports IPv6 well, `ssh -6 ssh-akhil-website.fly.dev` can work without buying IPv4
- if their network is IPv4-only or has weak IPv6 support, the SSH path will fail even though the website still loads

So this is good for testing with friends, but not something to promise as universal public access.
