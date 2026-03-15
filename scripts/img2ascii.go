package main

import (
	"fmt"
	_ "image/png"
	"os"
	"strings"

	"github.com/disintegration/imaging"
)

// ASCII charset from dark to light
const asciiChars = " .:-=+*#%@"

func main() {
	if len(os.Args) < 2 {
		println("Usage: img2ascii <input.png> [width] [output.txt]")
		os.Exit(1)
	}

	inputFile := os.Args[1]
	width := 60 // Default width
	outputFile := "assets/generated/portrait.txt"

	if len(os.Args) > 2 {
		// Try to parse as width
		_, err := fmt.Sscanf(os.Args[2], "%d", &width)
		if err != nil || width <= 0 {
			// Not a valid width, treat as output file
			outputFile = os.Args[2]
			width = 60
		}
	}

	if len(os.Args) > 3 {
		outputFile = os.Args[3]
	}

	// Load image
	img, err := imaging.Open(inputFile)
	if err != nil {
		println("Error loading image:", err.Error())
		os.Exit(1)
	}

	bounds := img.Bounds()
	fmt.Printf("Original image size: %dx%d\n", bounds.Dx(), bounds.Dy())

	// Calculate height to maintain aspect ratio (ASCII chars are ~2x taller than wide)
	aspectRatio := float64(bounds.Dy()) / float64(bounds.Dx()) / 2.0
	height := int(float64(width) * aspectRatio)

	fmt.Printf("Target ASCII size: %dx%d\n", width, height)

	// Resize image
	img = imaging.Resize(img, width, height, imaging.Lanczos)

	// Convert to grayscale and ASCII
	var asciiArt strings.Builder
	grayImg := imaging.Grayscale(img)

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			color := grayImg.At(x, y)
			r, g, b, _ := color.RGBA()
			// Convert to brightness (0-255)
			// RGBA values are 16-bit (0-65535), so we need to divide by 256
			brightness := (uint32(r) + uint32(g) + uint32(b)) / 3 / 256
			charIndex := int(float64(brightness) / 255.0 * float64(len(asciiChars)-1))
			if charIndex >= len(asciiChars) {
				charIndex = len(asciiChars) - 1
			}
			if charIndex < 0 {
				charIndex = 0
			}
			asciiArt.WriteByte(asciiChars[charIndex])
		}
		asciiArt.WriteByte('\n')
	}

	// Write to file
	err = os.WriteFile(outputFile, []byte(asciiArt.String()), 0644)
	if err != nil {
		println("Error writing output:", err.Error())
		os.Exit(1)
	}

	fmt.Printf("Generated ASCII art: %s (%d lines)\n", outputFile, height)
}
