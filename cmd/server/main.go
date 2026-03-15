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
