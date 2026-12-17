package prettyprint

import (
	"testing"

	"github.com/engmtcdrm/go-ansi"
	"github.com/stretchr/testify/assert"
)

// Tests for [Fg24Bit] function.
func Test_Fg24Bit(t *testing.T) {
	expected := "\x1b[38;2;255;128;64m" + testInputStr + ansi.Default
	result := Fg24Bit(255, 128, 64, testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [Fg24Bit] function with boundary color values.
func Test_Fg24BitBoundaryValues(t *testing.T) {
	// Test with all values 0 (should work)
	result := Fg24Bit(0, 0, 0, testInputStr)
	expected := "\x1b[38;2;0;0;0m" + testInputStr + ansi.Default
	assert.Equal(t, expected, result)

	// Test with all values 255 (should work)
	result = Fg24Bit(255, 255, 255, testInputStr)
	expected = "\x1b[38;2;255;255;255m" + testInputStr + ansi.Default
	assert.Equal(t, expected, result)
}

// Tests for [Fg24Bit] function with invalid color values.
func Test_Fg24BitInvalidColor(t *testing.T) {
	// Test with R value > 255 (should return plain text)
	result := Fg24Bit(256, 128, 64, testInputStr)
	assert.Equal(t, testInputStr, result)

	// Test with G value > 255 (should return plain text)
	result = Fg24Bit(255, 256, 64, testInputStr)
	assert.Equal(t, testInputStr, result)

	// Test with B value > 255 (should return plain text)
	result = Fg24Bit(255, 128, 256, testInputStr)
	assert.Equal(t, testInputStr, result)

	// Test with negative R value (should return plain text)
	result = Fg24Bit(-1, 128, 64, testInputStr)
	assert.Equal(t, testInputStr, result)

	// Test with negative G value (should return plain text)
	result = Fg24Bit(255, -1, 64, testInputStr)
	assert.Equal(t, testInputStr, result)

	// Test with negative B value (should return plain text)
	result = Fg24Bit(255, 128, -1, testInputStr)
	assert.Equal(t, testInputStr, result)
}

// Tests for [Fg24Bitf] function.
func Test_Fg24Bitf(t *testing.T) {
	expected := "\x1b[38;2;255;128;64m" + expectedStrAll + ansi.Default
	result := Fg24Bitf(255, 128, 64, "%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [Fg24Bitf] function with invalid color values.
func Test_Fg24BitfInvalidColor(t *testing.T) {
	// Test with R value > 255 (should return plain text)
	result := Fg24Bitf(256, 128, 64, "%s %d", testInputStr, testInputInt)
	assert.Equal(t, expectedStrAll, result)

	// Test with G value > 255 (should return plain text)
	result = Fg24Bitf(255, 256, 64, "%s %d", testInputStr, testInputInt)
	assert.Equal(t, expectedStrAll, result)

	// Test with B value > 255 (should return plain text)
	result = Fg24Bitf(255, 128, 256, "%s %d", testInputStr, testInputInt)
	assert.Equal(t, expectedStrAll, result)

	// Test with negative R value (should return plain text)
	result = Fg24Bitf(-1, 128, 64, "%s %d", testInputStr, testInputInt)
	assert.Equal(t, expectedStrAll, result)

	// Test with negative G value (should return plain text)
	result = Fg24Bitf(255, -1, 64, "%s %d", testInputStr, testInputInt)
	assert.Equal(t, expectedStrAll, result)

	// Test with negative B value (should return plain text)
	result = Fg24Bitf(255, 128, -1, "%s %d", testInputStr, testInputInt)
	assert.Equal(t, expectedStrAll, result)
}

// Tests for [Fg8Bit] function.
func Test_Fg8Bit(t *testing.T) {
	expected := "\x1b[38;5;42m" + testInputStr + ansi.Default
	result := Fg8Bit(42, testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [Fg8Bit] function with boundary color values.
func Test_Fg8BitBoundaryValues(t *testing.T) {
	// Test with color value 0 (should work)
	result := Fg8Bit(0, testInputStr)
	expected := "\x1b[38;5;0m" + testInputStr + ansi.Default
	assert.Equal(t, expected, result)

	// Test with color value 255 (should work)
	result = Fg8Bit(255, testInputStr)
	expected = "\x1b[38;5;255m" + testInputStr + ansi.Default
	assert.Equal(t, expected, result)
}

// Tests for [Fg8Bit] function with invalid color values.
func Test_Fg8BitInvalidColor(t *testing.T) {
	// Test with color value > 255 (should return plain text)
	result := Fg8Bit(256, testInputStr)
	assert.Equal(t, testInputStr, result)

	// Test with negative color value (should return plain text)
	result = Fg8Bit(-1, testInputStr)
	assert.Equal(t, testInputStr, result)
}

// Tests for [Fg8Bitf] function.
func Test_Fg8Bitf(t *testing.T) {
	expected := "\x1b[38;5;42m" + expectedStrAll + ansi.Default
	result := Fg8Bitf(42, "%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [Fg8Bitf] function with invalid color values.
func Test_Fg8BitfInvalidColor(t *testing.T) {
	// Test with color value > 255 (should return plain text)
	result := Fg8Bitf(256, "%s %d", testInputStr, testInputInt)
	assert.Equal(t, expectedStrAll, result)

	// Test with negative color value (should return plain text)
	result = Fg8Bitf(-1, "%s %d", testInputStr, testInputInt)
	assert.Equal(t, expectedStrAll, result)
}
