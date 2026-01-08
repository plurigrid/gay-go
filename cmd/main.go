package main

import (
	"fmt"

	gay "gay-go"
)

func main() {
	// Run SPI verification
	gay.VerifySPI()

	// Print values for cross-language verification
	gay.PrintValues(10)

	// Show sample colors
	fmt.Println("\nSample colors:")
	fmt.Println("──────────────")
	indices := []int{0, 1, 5, 10, 42}
	for _, i := range indices {
		c := gay.ColorAtDefault(i)
		fmt.Printf("  [%3d] %s  L=%.1f C=%.1f H=%.1f\n",
			i, c.Hex, c.L, c.C, c.H)
	}
	fmt.Println()
}
