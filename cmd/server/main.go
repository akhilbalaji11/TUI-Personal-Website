package main

import (
	"fmt"
	"log"
	"os"

	"github.com/charmbracelet/wish"
	"ssh-tui-website/internal/app"
)

func main() {
	port := "9999"
	if p := os.Getenv("PORT"); p != "" {
		port = p
	}

	// Load or generate SSH host key
	hostKey, err := app.GetHostKey("")
	if err != nil {
		log.Fatalf("Failed to load host key: %v", err)
	}

	// Create Wish server with Bubble Tea middleware
	s, err := wish.NewServer(
		wish.WithAddress(":"+port),
		wish.WithHostKeyPEM(hostKey),
		wish.WithMiddleware(app.BubbleTeaHandler()),
	)
	if err != nil {
		log.Fatalf("Failed to create server: %v", err)
	}

	fmt.Printf("Starting SSH TUI server on port %s\n", port)
	if err := s.ListenAndServe(); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
