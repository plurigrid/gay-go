package gay

import (
	"testing"
)

func TestSplitMix64Determinism(t *testing.T) {
	rng1 := GaySeedRNG()
	rng2 := GaySeedRNG()

	for i := 0; i < 100; i++ {
		v1 := rng1.NextU64()
		v2 := rng2.NextU64()
		if v1 != v2 {
			t.Errorf("Values differ at index %d: %x != %x", i, v1, v2)
		}
	}
}

func TestSplitMix64Conformance(t *testing.T) {
	rng := GaySeedRNG()

	for i, expected := range ExpectedValues {
		val := rng.NextU64()
		if val != expected {
			t.Errorf("[%d] Got 0x%016x, expected 0x%016x", i, val, expected)
		}
	}
}

func TestNextF64Range(t *testing.T) {
	rng := GaySeedRNG()

	for i := 0; i < 1000; i++ {
		val := rng.NextF64()
		if val < 0 || val >= 1 {
			t.Errorf("NextF64 returned %f, expected [0, 1)", val)
		}
	}
}

func TestSplit(t *testing.T) {
	rng := GaySeedRNG()
	split1 := rng.Split()
	split2 := rng.Split()

	v1 := split1.NextU64()
	v2 := split2.NextU64()

	if v1 == v2 {
		t.Error("Split RNGs should produce different values")
	}
}

func TestColorAtDeterminism(t *testing.T) {
	for i := 0; i < 100; i++ {
		c1 := ColorAtDefault(i)
		c2 := ColorAtDefault(i)

		if c1.L != c2.L || c1.C != c2.C || c1.H != c2.H {
			t.Errorf("[%d] Colors differ: %v != %v", i, c1, c2)
		}
	}
}

func TestLCHToRGB(t *testing.T) {
	rng := GaySeedRNG()

	for i := 0; i < 100; i++ {
		lch := rng.RandomLCH()
		rgb := lch.ToRGB()

		if rgb.R < 0 || rgb.R > 1 || rgb.G < 0 || rgb.G > 1 || rgb.B < 0 || rgb.B > 1 {
			t.Errorf("RGB values out of range: %v", rgb)
		}
	}
}

func TestRGBToHex(t *testing.T) {
	tests := []struct {
		rgb      RGB
		expected string
	}{
		{RGB{0, 0, 0}, "#000000"},
		{RGB{1, 1, 1}, "#FFFFFF"},
		{RGB{1, 0, 0}, "#FF0000"},
		{RGB{0, 1, 0}, "#00FF00"},
		{RGB{0, 0, 1}, "#0000FF"},
	}

	for _, tt := range tests {
		hex := tt.rgb.ToHex()
		if hex != tt.expected {
			t.Errorf("RGB%v.ToHex() = %s, expected %s", tt.rgb, hex, tt.expected)
		}
	}
}

func TestInterleaver(t *testing.T) {
	il := NewInterleaver(GaySeed, 2)

	result1 := il.NextColor()
	if result1.Phase != 0 {
		t.Errorf("First phase should be 0, got %d", result1.Phase)
	}

	result2 := il.NextColor()
	if result2.Phase != 1 {
		t.Errorf("Second phase should be 1, got %d", result2.Phase)
	}

	result3 := il.NextColor()
	if result3.Phase != 0 || result3.Step != 1 {
		t.Errorf("Third phase should be 0 step 1, got phase=%d step=%d",
			result3.Phase, result3.Step)
	}
}

func TestXORColor(t *testing.T) {
	il := NewInterleaver(GaySeed, 2)

	// (0,0) and (1,1) have parity 0
	// (0,1) and (1,0) have parity 1
	_ = il.XORColor(0, 0)
	_ = il.XORColor(0, 1)
	_ = il.XORColor(1, 0)
	_ = il.XORColor(1, 1)

	// Just verify no panics
}

func BenchmarkNextU64(b *testing.B) {
	rng := GaySeedRNG()
	for i := 0; i < b.N; i++ {
		rng.NextU64()
	}
}

func BenchmarkRandomColor(b *testing.B) {
	rng := GaySeedRNG()
	for i := 0; i < b.N; i++ {
		rng.RandomColor()
	}
}

func BenchmarkColorAt(b *testing.B) {
	for i := 0; i < b.N; i++ {
		ColorAtDefault(i % 1000)
	}
}
