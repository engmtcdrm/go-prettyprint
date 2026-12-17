package prettyprint

import (
	"testing"

	"github.com/engmtcdrm/go-ansi"
	"github.com/stretchr/testify/assert"
)

// Tests for [Bg24Bit] function.
func Test_Bg24Bit(t *testing.T) {
	expected := "\x1b[48;2;255;128;64m" + inputStr + ansi.DefaultBg
	result := Bg24Bit(255, 128, 64, inputStr)
	assert.Equal(t, expected, result)
}

// Tests for [Bg24Bit] boundary values.
func Test_Bg24BitBoundaryValues(t *testing.T) {
	// Test with all values 0 (should work)
	result := Bg24Bit(0, 0, 0, inputStr)
	expected := "\x1b[48;2;0;0;0m" + inputStr + ansi.DefaultBg
	assert.Equal(t, expected, result)

	// Test with all values 255 (should work)
	result = Bg24Bit(255, 255, 255, inputStr)
	expected = "\x1b[48;2;255;255;255m" + inputStr + ansi.DefaultBg
	assert.Equal(t, expected, result)
}

// Tests for [Bg24Bit] invalid color handling.
func Test_Bg24BitInvalidColor(t *testing.T) {
	// Test with R value > 255 (should return plain text)
	result := Bg24Bit(256, 128, 64, inputStr)
	assert.Equal(t, "test", result)

	// Test with G value > 255 (should return plain text)
	result = Bg24Bit(255, 256, 64, inputStr)
	assert.Equal(t, "test", result)

	// Test with B value > 255 (should return plain text)
	result = Bg24Bit(255, 128, 256, inputStr)
	assert.Equal(t, "test", result)

	// Test with negative R value (should return plain text)
	result = Bg24Bit(-1, 128, 64, inputStr)
	assert.Equal(t, "test", result)

	// Test with negative G value (should return plain text)
	result = Bg24Bit(255, -1, 64, inputStr)
	assert.Equal(t, "test", result)

	// Test with negative B value (should return plain text)
	result = Bg24Bit(255, 128, -1, inputStr)
	assert.Equal(t, "test", result)
}

// Tests for [Bg24Bitf] function.
func Test_Bg24Bitf(t *testing.T) {
	expected := "\x1b[48;2;255;128;64m" + expectedStrAll + ansi.DefaultBg
	result := Bg24Bitf(255, 128, 64, "test %d", 123)
	assert.Equal(t, expected, result)
}

// Tests for [Bg24Bitf] invalid color handling.
func Test_Bg24BitfInvalidColor(t *testing.T) {
	// Test with R value > 255 (should return plain text)
	result := Bg24Bitf(256, 128, 64, "test %d", 123)
	assert.Equal(t, "test 123", result)

	// Test with G value > 255 (should return plain text)
	result = Bg24Bitf(255, 256, 64, "test %d", 123)
	assert.Equal(t, "test 123", result)

	// Test with B value > 255 (should return plain text)
	result = Bg24Bitf(255, 128, 256, "test %d", 123)
	assert.Equal(t, "test 123", result)

	// Test with negative R value (should return plain text)
	result = Bg24Bitf(-1, 128, 64, "test %d", 123)
	assert.Equal(t, "test 123", result)

	// Test with negative G value (should return plain text)
	result = Bg24Bitf(255, -1, 64, "test %d", 123)
	assert.Equal(t, "test 123", result)

	// Test with negative B value (should return plain text)
	result = Bg24Bitf(255, 128, -1, "test %d", 123)
	assert.Equal(t, "test 123", result)
}

// Tests for [Bg8Bit] function.
func Test_Bg8Bit(t *testing.T) {
	expected := "\x1b[48;5;42m" + inputStr + ansi.DefaultBg
	result := Bg8Bit(42, inputStr)
	assert.Equal(t, expected, result)
}

// Tests for [Bg8Bit] boundary values.
func Test_Bg8BitBoundaryValues(t *testing.T) {
	// Test with color value 0 (should work)
	result := Bg8Bit(0, inputStr)
	expected := "\x1b[48;5;0m" + inputStr + ansi.DefaultBg
	assert.Equal(t, expected, result)

	// Test with color value 255 (should work)
	result = Bg8Bit(255, inputStr)
	expected = "\x1b[48;5;255m" + inputStr + ansi.DefaultBg
	assert.Equal(t, expected, result)
}

// Tests for [Bg8Bit] invalid color handling.
func Test_Bg8BitInvalidColor(t *testing.T) {
	// Test with color value > 255 (should return plain text)
	result := Bg8Bit(256, inputStr)
	assert.Equal(t, "test", result)

	// Test with negative color value (should return plain text)
	result = Bg8Bit(-1, inputStr)
	assert.Equal(t, "test", result)
}

// Tests for [Bg8Bitf] function.
func Test_Bg8Bitf(t *testing.T) {
	expected := "\x1b[48;5;42m" + expectedStrAll + ansi.DefaultBg
	result := Bg8Bitf(42, "test %d", 123)
	assert.Equal(t, expected, result)
}

// Tests for [Bg8Bitf] invalid color handling.
func Test_Bg8BitfInvalidColor(t *testing.T) {
	// Test with color value > 255 (should return plain text)
	result := Bg8Bitf(256, "test %d", 123)
	assert.Equal(t, "test 123", result)

	// Test with negative color value (should return plain text)
	result = Bg8Bitf(-1, "test %d", 123)
	assert.Equal(t, "test 123", result)
}
