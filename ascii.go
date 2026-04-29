package main

import (
	"fmt"
	img "image"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"os"
)

// ASCII characters from darkest to lightest
const asciiChars = "@#S%*+;:,."

// ImageToASCII converts an image file to ASCII art and prints it
func ImageToASCII(filename string, width int) error {
	// Open the image file
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	// Decode the image
	image, _, err := img.Decode(file)
	if err != nil {
		return err
	}

	// Get image dimensions
	bounds := image.Bounds()
	origWidth := bounds.Dx()
	origHeight := bounds.Dy()

	// Calculate aspect ratio
	aspectRatio := float64(origHeight) / float64(origWidth)

	// Adjust height (characters are taller than wide)
	height := int(math.Round(float64(width) * aspectRatio * 0.5))

	// Determine sampling steps
	xStep := float64(origWidth) / float64(width)
	yStep := float64(origHeight) / float64(height)

	// Loop through scaled output
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			// Map to original image coordinates
			px := int(float64(x) * xStep)
			py := int(float64(y) * yStep)

			// Get pixel color
			r, g, b, _ := image.At(px, py).RGBA()

			// Compute brightness (simple average)
			brightness := (float64(r) + float64(g) + float64(b)) / (65535.0 * 3.0)

			// Map brightness to ASCII character
			index := int(brightness * float64(len(asciiChars)-1))

			// Print character
			fmt.Print(string(asciiChars[index]))
		}
		fmt.Println()
	}

	return nil
}