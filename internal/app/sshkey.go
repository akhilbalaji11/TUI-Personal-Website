package app

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/crypto/ssh"
)

const (
	defaultKeySize = 4096
	defaultKeyPath = "host_key"
)

// GetHostKey loads or generates the SSH host key and returns PEM bytes
func GetHostKey(keyPath string) ([]byte, error) {
	if keyPath == "" {
		keyPath = defaultKeyPath
	}

	// Try to load existing key
	keyBytes, err := loadExistingKey(keyPath)
	if err == nil {
		return keyBytes, nil
	}

	// Generate new key if none exists
	return generateAndSaveKey(keyPath)
}

// GetHostKeySigner loads or generates the SSH host key and returns a Signer
func GetHostKeySigner(keyPath string) (ssh.Signer, error) {
	keyBytes, err := GetHostKey(keyPath)
	if err != nil {
		return nil, err
	}

	return ssh.ParsePrivateKey(keyBytes)
}

func loadExistingKey(keyPath string) ([]byte, error) {
	keyBytes, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read host key: %w", err)
	}

	return keyBytes, nil
}

func generateAndSaveKey(keyPath string) ([]byte, error) {
	// Generate RSA key
	privateKey, err := rsa.GenerateKey(rand.Reader, defaultKeySize)
	if err != nil {
		return nil, fmt.Errorf("failed to generate private key: %w", err)
	}

	// Marshal to PEM
	keyBlock, err := ssh.MarshalPrivateKey(privateKey, "")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal private key: %w", err)
	}

	// Encode PEM block to bytes
	keyBytes := pem.EncodeToMemory(keyBlock)

	// Ensure directory exists
	dir := filepath.Dir(keyPath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, fmt.Errorf("failed to create key directory: %w", err)
	}

	// Write key to disk
	if err := os.WriteFile(keyPath, keyBytes, 0600); err != nil {
		return nil, fmt.Errorf("failed to write host key: %w", err)
	}

	fmt.Printf("Generated new SSH host key at: %s\n", keyPath)
	return keyBytes, nil
}
