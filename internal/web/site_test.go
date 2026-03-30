package web

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestNewServerServesHomeAndHealth(t *testing.T) {
	t.Setenv("PUBLIC_SSH_HOST", "")
	t.Setenv("PUBLIC_SSH_PORT", "")
	t.Setenv("SSH_PORT", "2222")

	handler, err := NewServer()
	if err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}

	healthReq := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	healthRes := httptest.NewRecorder()
	handler.ServeHTTP(healthRes, healthReq)

	if healthRes.Code != http.StatusOK {
		t.Fatalf("healthz status = %d", healthRes.Code)
	}

	homeReq := httptest.NewRequest(http.MethodGet, "http://localhost:8080/", nil)
	homeReq.Host = "localhost:8080"
	homeRes := httptest.NewRecorder()
	handler.ServeHTTP(homeRes, homeReq)

	if homeRes.Code != http.StatusOK {
		t.Fatalf("home status = %d", homeRes.Code)
	}

	body, err := io.ReadAll(homeRes.Result().Body)
	if err != nil {
		t.Fatalf("read home body: %v", err)
	}

	html := string(body)
	for _, snippet := range []string{
		"AKHIL",
		"Building intelligent systems &amp; creative experiences",
		"Grandma Guard",
		"linkedin.com/in/akhilbalaji11",
		"browser-native version of the same TUI portfolio",
		"ssh -p 2222 localhost",
		"Local / LAN",
	} {
		if !strings.Contains(html, snippet) {
			t.Fatalf("expected %q in rendered HTML", snippet)
		}
	}
}

func TestBuildSSHAccessUsesPublicIPv6CommandWhenConfigured(t *testing.T) {
	t.Setenv("PUBLIC_SSH_HOST", "ssh-akhil-website.fly.dev")
	t.Setenv("PUBLIC_SSH_PORT", "22")
	t.Setenv("SSH_PORT", "2222")

	req := httptest.NewRequest(http.MethodGet, "https://ssh-akhil-website.fly.dev/", nil)
	req.Host = "ssh-akhil-website.fly.dev"

	access := buildSSHAccess(req)

	if access.Command != "ssh -6 ssh-akhil-website.fly.dev" {
		t.Fatalf("unexpected command: %s", access.Command)
	}
	if access.Mode != "IPv6 Experimental" {
		t.Fatalf("unexpected mode: %s", access.Mode)
	}
}

func TestMain(m *testing.M) {
	// Ensure the process environment remains stable across tests that rely on env-driven rendering.
	os.Exit(m.Run())
}
