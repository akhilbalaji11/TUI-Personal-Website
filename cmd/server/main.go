package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/charmbracelet/lipgloss"
	sshpkg "github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish"
	"github.com/muesli/termenv"
	"ssh-tui-website/internal/app"
	"ssh-tui-website/internal/web"
)

func main() {
	httpPort := os.Getenv("PORT")
	if httpPort == "" {
		httpPort = "8080"
	}

	sshPort := os.Getenv("SSH_PORT")
	if sshPort == "" {
		sshPort = "2222"
	}

	httpHandler, err := web.NewServer()
	if err != nil {
		log.Fatalf("failed to initialize web site: %v", err)
	}

	sshServer, err := newSSHServer(sshPort, os.Getenv("SSH_HOST_KEY_PATH"))
	if err != nil {
		log.Fatalf("failed to initialize SSH TUI: %v", err)
	}

	httpServer := &http.Server{
		Addr:              ":" + httpPort,
		Handler:           httpHandler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 2)

	go func() {
		log.Printf("Starting terminal-style web server on http://localhost:%s", httpPort)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- fmt.Errorf("web server: %w", err)
		}
	}()

	go func() {
		log.Printf("Starting SSH TUI on ssh://localhost:%s", sshPort)
		log.Printf("Connect locally with: ssh -p %s localhost", sshPort)
		if err := sshServer.ListenAndServe(); err != nil {
			errCh <- fmt.Errorf("ssh server: %w", err)
		}
	}()

	if err := <-errCh; err != nil {
		log.Fatal(err)
	}
}

func newSSHServer(port string, keyPath string) (*sshpkg.Server, error) {
	lipgloss.SetColorProfile(termenv.ANSI256)
	lipgloss.SetHasDarkBackground(true)

	hostKey, err := app.GetHostKey(keyPath)
	if err != nil {
		return nil, fmt.Errorf("load host key: %w", err)
	}

	server, err := wish.NewServer(
		wish.WithAddress(":"+port),
		wish.WithHostKeyPEM(hostKey),
		wish.WithPublicKeyAuth(func(_ sshpkg.Context, _ sshpkg.PublicKey) bool { return true }),
		wish.WithPasswordAuth(func(_ sshpkg.Context, _ string) bool { return true }),
		wish.WithMiddleware(app.BubbleTeaHandler()),
	)
	if err != nil {
		return nil, err
	}

	return server, nil
}
