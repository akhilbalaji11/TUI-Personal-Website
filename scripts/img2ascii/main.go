package main

import (
	"fmt"
	"image/color"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"os"
	"strings"

	"github.com/disintegration/imaging"
)

// Braille Unicode block: U+2800 to U+28FF
// Each character is a 2-wide x 4-tall dot grid.
// Dot positions map to bit offsets:
//
//	(0,0)=0x01  (1,0)=0x08
//	(0,1)=0x02  (1,1)=0x10
//	(0,2)=0x04  (1,2)=0x20
//	(0,3)=0x40  (1,3)=0x80
var brailleBits = [4][2]rune{
	{0x01, 0x08},
	{0x02, 0x10},
	{0x04, 0x20},
	{0x40, 0x80},
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: img2ascii <input.png> [width] [output.txt]")
		fmt.Println("  width = number of braille characters wide (default 70)")
		os.Exit(1)
	}

	inputFile := os.Args[1]
	width := 70
	outputFile := "assets/generated/portrait.txt"

	if len(os.Args) > 2 {
		_, err := fmt.Sscanf(os.Args[2], "%d", &width)
		if err != nil || width <= 0 {
			outputFile = os.Args[2]
			width = 70
		}
	}
	if len(os.Args) > 3 {
		outputFile = os.Args[3]
	}

	img, err := imaging.Open(inputFile)
	if err != nil {
		fmt.Println("Error loading image:", err.Error())
		os.Exit(1)
	}

	bounds := img.Bounds()
	fmt.Printf("Original image size: %dx%d\n", bounds.Dx(), bounds.Dy())

	// Each braille cell covers 2 pixels wide and 4 pixels tall.
	pixelWidth := width * 2
	aspectRatio := float64(bounds.Dy()) / float64(bounds.Dx())
	pixelHeight := int(float64(pixelWidth) * aspectRatio)
	// Round up to multiple of 4 for clean braille grid.
	pixelHeight = ((pixelHeight + 3) / 4) * 4
	charHeight := pixelHeight / 4

	fmt.Printf("Pixel grid: %dx%d -> Braille chars: %dx%d\n", pixelWidth, pixelHeight, width, charHeight)

	resized := imaging.Resize(img, pixelWidth, pixelHeight, imaging.Lanczos)
	resized = imaging.AdjustContrast(resized, 30)
	grayImg := imaging.Grayscale(resized)

	// Gather brightness stats for adaptive thresholding.
	var sum float64
	var vals []float64
	for y := 0; y < pixelHeight; y++ {
		for x := 0; x < pixelWidth; x++ {
			gray := color.GrayModel.Convert(grayImg.At(x, y)).(color.Gray).Y
			v := float64(gray) / 255.0
			vals = append(vals, v)
			sum += v
		}
	}
	mean := sum / float64(len(vals))

	// Use mean-based threshold with gamma correction.
	threshold := mean * 0.65
	_ = math.Abs(0) // ensure math import used

	var art strings.Builder
	for cy := 0; cy < charHeight; cy++ {
		for cx := 0; cx < width; cx++ {
			var brailleCode rune = 0x2800
			for dy := 0; dy < 4; dy++ {
				for dx := 0; dx < 2; dx++ {
					px := cx*2 + dx
					py := cy*4 + dy
					if px < pixelWidth && py < pixelHeight {
						gray := color.GrayModel.Convert(grayImg.At(px, py)).(color.Gray).Y
						brightness := float64(gray) / 255.0
						// Dark pixels get dots (inverted: dark = detail).
						if brightness < threshold {
							brailleCode |= brailleBits[dy][dx]
						}
					}
				}
			}
			art.WriteRune(brailleCode)
		}
		art.WriteByte('\n')
	}

	err = os.WriteFile(outputFile, []byte(art.String()), 0644)
	if err != nil {
		fmt.Println("Error writing output:", err.Error())
		os.Exit(1)
	}

	fmt.Printf("Generated braille art: %s (%d lines, %d chars wide)\n", outputFile, charHeight, width)
}
