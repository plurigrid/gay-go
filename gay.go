// Package gay implements Strong Parallelism Invariance (SPI) color generation.
//
// SplitMix64 PRNG for deterministic color generation.
// Same seed + index = same color across all implementations.
//
// Verified conformance with: Rust, Dart, TypeScript, Common Lisp,
// Julia, Clojure, Babashka, Joker, C, i8086 ASM
package gay

import (
	"fmt"
	"math"
)

// Constants for SplitMix64 PRNG
const (
	GaySeed uint64 = 0x6761795f636f6c6f // "gay_colo" as bytes
	Golden  uint64 = 0x9e3779b97f4a7c15
	Mix1    uint64 = 0xbf58476d1ce4e5b9
	Mix2    uint64 = 0x94d049bb133111eb
)

// SplitMix64 is a fast splittable PRNG.
type SplitMix64 struct {
	state uint64
}

// NewSplitMix64 creates a new RNG with the given seed.
func NewSplitMix64(seed uint64) *SplitMix64 {
	return &SplitMix64{state: seed}
}

// GaySeedRNG creates a new RNG with the Gay.jl default seed.
func GaySeedRNG() *SplitMix64 {
	return NewSplitMix64(GaySeed)
}

// State returns the current state for hopping/serialization.
func (rng *SplitMix64) State() uint64 {
	return rng.state
}

// FromState creates an RNG from a hopped state.
func FromState(state uint64) *SplitMix64 {
	return &SplitMix64{state: state}
}

// NextU64 generates the next uint64 value.
func (rng *SplitMix64) NextU64() uint64 {
	rng.state += Golden
	z := rng.state
	z = (z ^ (z >> 30)) * Mix1
	z = (z ^ (z >> 27)) * Mix2
	return z ^ (z >> 31)
}

// NextF64 generates a float64 in [0, 1).
func (rng *SplitMix64) NextF64() float64 {
	val := rng.NextU64()
	return float64(val>>11) / float64(1<<53)
}

// Split creates a new independent RNG stream.
func (rng *SplitMix64) Split() *SplitMix64 {
	v1 := rng.NextU64()
	v2 := rng.NextU64()
	return NewSplitMix64(v1 ^ v2)
}

// LCH represents a color in LCH (Lightness, Chroma, Hue) space.
type LCH struct {
	L float64 // Lightness 0-100
	C float64 // Chroma 0-150
	H float64 // Hue 0-360
}

// RGB represents a color in RGB space with values 0-1.
type RGB struct {
	R, G, B float64
}

// Color contains both LCH and RGB representations plus hex string.
type Color struct {
	LCH
	RGB
	Hex string
}

// RandomLCH generates a random LCH color.
func (rng *SplitMix64) RandomLCH() LCH {
	return LCH{
		L: rng.NextF64() * 100.0,
		C: rng.NextF64() * 150.0,
		H: rng.NextF64() * 360.0,
	}
}

// ToRGB converts LCH to RGB (simplified, no gamut mapping).
func (lch LCH) ToRGB() RGB {
	hRad := lch.H * math.Pi / 180.0
	clamp := func(x float64) float64 {
		if x < 0 {
			return 0
		}
		if x > 1 {
			return 1
		}
		return x
	}
	return RGB{
		R: clamp(lch.L/100.0 + (lch.C/150.0)*math.Cos(hRad)),
		G: clamp(lch.L/100.0 + (lch.C/150.0)*math.Cos(hRad-2.094)),
		B: clamp(lch.L/100.0 + (lch.C/150.0)*math.Cos(hRad+2.094)),
	}
}

// ToHex converts RGB to hex string.
func (rgb RGB) ToHex() string {
	toByte := func(x float64) int {
		v := int(x * 255)
		if v < 0 {
			return 0
		}
		if v > 255 {
			return 255
		}
		return v
	}
	return fmt.Sprintf("#%02X%02X%02X", toByte(rgb.R), toByte(rgb.G), toByte(rgb.B))
}

// RandomColor generates a random color with all representations.
func (rng *SplitMix64) RandomColor() Color {
	lch := rng.RandomLCH()
	rgb := lch.ToRGB()
	return Color{
		LCH: lch,
		RGB: rgb,
		Hex: rgb.ToHex(),
	}
}

// ColorAt returns the color at a specific index in the deterministic sequence.
func ColorAt(index int, seed uint64) Color {
	rng := NewSplitMix64(seed)
	for i := 0; i < index; i++ {
		rng.Split()
	}
	return rng.Split().RandomColor()
}

// ColorAtDefault returns the color at index using the default Gay seed.
func ColorAtDefault(index int) Color {
	return ColorAt(index, GaySeed)
}

// Interleaver manages multiple interleaved SPI streams.
type Interleaver struct {
	streams      []*SplitMix64
	currentPhase int
	step         int
}

// NewInterleaver creates n interleaved SPI streams.
func NewInterleaver(seed uint64, n int) *Interleaver {
	streams := make([]*SplitMix64, n)
	for i := 0; i < n; i++ {
		streams[i] = NewSplitMix64(seed ^ (uint64(i) * Golden))
	}
	return &Interleaver{
		streams:      streams,
		currentPhase: 0,
		step:         0,
	}
}

// InterleavedColor represents a color with its phase and step info.
type InterleavedColor struct {
	Color Color
	Phase int
	Step  int
}

// NextColor gets the next color from the current stream, then advances.
func (il *Interleaver) NextColor() InterleavedColor {
	phase := il.currentPhase
	color := il.streams[phase].RandomColor()

	il.currentPhase = (il.currentPhase + 1) % len(il.streams)
	if il.currentPhase == 0 {
		il.step++
	}

	return InterleavedColor{
		Color: color,
		Phase: phase,
		Step:  il.step,
	}
}

// SublatticeColor gets a color for a specific sublattice (by parity).
func (il *Interleaver) SublatticeColor(parity int) Color {
	idx := parity % len(il.streams)
	return il.streams[idx].RandomColor()
}

// XORColor gets color for bond (i,j) based on XOR parity.
func (il *Interleaver) XORColor(i, j int) Color {
	parity := (i ^ j) & 1
	return il.SublatticeColor(parity)
}

// ExpectedValues are the reference values for SPI conformance testing.
var ExpectedValues = []uint64{
	0xf061ebbc2ca74d78,
	0x34dc5aa0b7117465,
	0x34370514cc4e9a8c,
	0xa66b2f717983d88f,
	0xa7c2259ca2cfa4ec,
	0xb5222cb8ae6e1886,
	0x2d2a5068d3880cb3,
	0x107400a7a6c604b2,
	0xfd581a239cb89b59,
	0xd726fcf3f1d357d5,
}

// VerifySPI runs SPI conformance tests.
func VerifySPI() bool {
	fmt.Println()
	fmt.Println("╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║  🏳️‍🌈 Gay.jl SPI - Go                                        ║")
	fmt.Println("╚════════════════════════════════════════════════════════════╝")
	fmt.Println()

	allPass := true

	// Test 1: Determinism
	fmt.Println("1. Determinism Test")
	fmt.Println("───────────────────")
	rng1 := GaySeedRNG()
	rng2 := GaySeedRNG()
	for i := 0; i < 10; i++ {
		v1 := rng1.NextU64()
		v2 := rng2.NextU64()
		if v1 == v2 {
			fmt.Printf("  [%d] ✓ Identical\n", i)
		} else {
			fmt.Printf("  [%d] ✗ Mismatch\n", i)
			allPass = false
		}
	}

	// Test 2: Cross-language conformance
	fmt.Println()
	fmt.Println("2. Cross-Language Conformance")
	fmt.Println("─────────────────────────────")
	rng3 := GaySeedRNG()
	for i := 0; i < 10; i++ {
		val := rng3.NextU64()
		expected := ExpectedValues[i]
		match := val == expected
		if i == 0 || i == 5 || i == 9 {
			status := "✓"
			if !match {
				status = "✗"
			}
			fmt.Printf("  [%d] %s 0x%016x\n", i, status, val)
		}
		if !match {
			allPass = false
		}
	}

	// Test 3: Color generation determinism
	fmt.Println()
	fmt.Println("3. Color Generation Determinism")
	fmt.Println("────────────────────────────────")
	for i := 0; i < 5; i++ {
		c1 := ColorAtDefault(i)
		c2 := ColorAtDefault(i)
		if c1.L == c2.L && c1.C == c2.C && c1.H == c2.H {
			fmt.Printf("  [%d] ✓ %s\n", i, c1.Hex)
		} else {
			fmt.Printf("  [%d] ✗ Colors differ\n", i)
			allPass = false
		}
	}

	// Summary
	fmt.Println()
	fmt.Println("════════════════════════════════════════════")
	if allPass {
		fmt.Println("✓ All SPI tests passed")
	} else {
		fmt.Println("✗ Some tests failed")
	}
	fmt.Println("════════════════════════════════════════════")
	fmt.Println()

	return allPass
}

// PrintValues prints the first n SplitMix64 values for verification.
func PrintValues(n int) {
	fmt.Printf("\nFirst %d values from GAY_SEED (0x%016x):\n", n, GaySeed)
	fmt.Println("────────────────────────────────────────")
	rng := GaySeedRNG()
	for i := 0; i < n; i++ {
		val := rng.NextU64()
		fmt.Printf("  [%d] val=0x%016x\n", i, val)
	}
}
