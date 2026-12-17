package prettyprint

import (
	"testing"

	"github.com/engmtcdrm/go-ansi"
	"github.com/stretchr/testify/assert"
)

// Tests for [Bg24Bit] function.
func Test_Bg24Bit(t *testing.T) {
	t.Run("should apply 24-bit background color correctly", func(t *testing.T) {
		expected := "\x1b[48;2;255;128;64m" + testInputStr + ansi.DefaultBg
		result := Bg24Bit(255, 128, 64, testInputStr)
		assert.Equal(t, expected, result)
	})

	t.Run("should apply 24-bit background color with all zeros correctly", func(t *testing.T) {
		result := Bg24Bit(0, 0, 0, testInputStr)
		expected := "\x1b[48;2;0;0;0m" + testInputStr + ansi.DefaultBg
		assert.Equal(t, expected, result)
	})

	t.Run("should apply 24-bit background color with all 255s correctly", func(t *testing.T) {
		result := Bg24Bit(255, 255, 255, testInputStr)
		expected := "\x1b[48;2;255;255;255m" + testInputStr + ansi.DefaultBg
		assert.Equal(t, expected, result)
	})

	t.Run("should return plain text when R is greater than 255", func(t *testing.T) {
		result := Bg24Bit(256, 128, 64, testInputStr)
		assert.Equal(t, testInputStr, result)
	})
	t.Run("should return plain text when G is greater than 255", func(t *testing.T) {
		result := Bg24Bit(255, 256, 64, testInputStr)
		assert.Equal(t, testInputStr, result)
	})

	t.Run("should return plain text when B is greater than 255", func(t *testing.T) {
		result := Bg24Bit(255, 128, 256, testInputStr)
		assert.Equal(t, testInputStr, result)
	})

	t.Run("should return plain text when R is negative", func(t *testing.T) {
		result := Bg24Bit(-1, 128, 64, testInputStr)
		assert.Equal(t, testInputStr, result)
	})

	t.Run("should return plain text when G is negative", func(t *testing.T) {
		result := Bg24Bit(255, -1, 64, testInputStr)
		assert.Equal(t, testInputStr, result)
	})

	t.Run("should return plain text when B is negative", func(t *testing.T) {
		result := Bg24Bit(255, 128, -1, testInputStr)
		assert.Equal(t, testInputStr, result)
	})
}

// Tests for [Bg24Bitf] function.
func Test_Bg24Bitf(t *testing.T) {
	t.Run("should apply 24-bit background color correctly with formatted string", func(t *testing.T) {
		expected := "\x1b[48;2;255;128;64m" + expectedStrAll + ansi.DefaultBg
		result := Bg24Bitf(255, 128, 64, "%s %d", testInputStr, testInputInt)
		assert.Equal(t, expected, result)
	})

	t.Run("should apply 24-bit background color with all zeros correctly", func(t *testing.T) {
		result := Bg24Bitf(0, 0, 0, "%s %d", testInputStr, testInputInt)
		expected := "\x1b[48;2;0;0;0m" + expectedStrAll + ansi.DefaultBg
		assert.Equal(t, expected, result)
	})

	t.Run("should apply 24-bit background color with all 255s correctly", func(t *testing.T) {
		result := Bg24Bitf(255, 255, 255, "%s %d", testInputStr, testInputInt)
		expected := "\x1b[48;2;255;255;255m" + expectedStrAll + ansi.DefaultBg
		assert.Equal(t, expected, result)
	})

	t.Run("should return plain text when R is greater than 255", func(t *testing.T) {
		result := Bg24Bitf(256, 128, 64, "%s %d", testInputStr, testInputInt)
		assert.Equal(t, expectedStrAll, result)
	})

	t.Run("should return plain text when G is greater than 255", func(t *testing.T) {
		result := Bg24Bitf(255, 256, 64, "%s %d", testInputStr, testInputInt)
		assert.Equal(t, expectedStrAll, result)
	})

	t.Run("should return plain text when B is greater than 255", func(t *testing.T) {
		result := Bg24Bitf(255, 128, 256, "%s %d", testInputStr, testInputInt)
		assert.Equal(t, expectedStrAll, result)
	})

	t.Run("should return plain text when R is negative", func(t *testing.T) {
		result := Bg24Bitf(-1, 128, 64, "%s %d", testInputStr, testInputInt)
		assert.Equal(t, expectedStrAll, result)
	})

	t.Run("should return plain text when G is negative", func(t *testing.T) {
		result := Bg24Bitf(255, -1, 64, "%s %d", testInputStr, testInputInt)
		assert.Equal(t, expectedStrAll, result)
	})

	t.Run("should return plain text when B is negative", func(t *testing.T) {
		result := Bg24Bitf(255, 128, -1, "%s %d", testInputStr, testInputInt)
		assert.Equal(t, expectedStrAll, result)
	})
}

// Tests for [Bg8Bit] function.
func Test_Bg8Bit(t *testing.T) {
	t.Run("should apply 8-bit background color correctly", func(t *testing.T) {
		expected := "\x1b[48;5;42m" + testInputStr + ansi.DefaultBg
		result := Bg8Bit(42, testInputStr)
		assert.Equal(t, expected, result)
	})

	t.Run("should apply 8-bit background color with value 0 correctly", func(t *testing.T) {
		result := Bg8Bit(0, testInputStr)
		expected := "\x1b[48;5;0m" + testInputStr + ansi.DefaultBg
		assert.Equal(t, expected, result)
	})

	t.Run("should apply 8-bit background color with value 255 correctly", func(t *testing.T) {
		result := Bg8Bit(255, testInputStr)
		expected := "\x1b[48;5;255m" + testInputStr + ansi.DefaultBg
		assert.Equal(t, expected, result)
	})

	t.Run("should return plain text when color value is greater than 255", func(t *testing.T) {
		result := Bg8Bit(256, testInputStr)
		assert.Equal(t, testInputStr, result)
	})

	t.Run("should return plain text when color value is negative", func(t *testing.T) {
		result := Bg8Bit(-1, testInputStr)
		assert.Equal(t, testInputStr, result)
	})
}

// Tests for [Bg8Bitf] function.
func Test_Bg8Bitf(t *testing.T) {
	t.Run("should apply 8-bit background color correctly with formatted string", func(t *testing.T) {
		expected := "\x1b[48;5;42m" + expectedStrAll + ansi.DefaultBg
		result := Bg8Bitf(42, "%s %d", testInputStr, testInputInt)
		assert.Equal(t, expected, result)
	})

	t.Run("should apply 8-bit background color with value 0 correctly", func(t *testing.T) {
		result := Bg8Bitf(0, "%s %d", testInputStr, testInputInt)
		expected := "\x1b[48;5;0m" + expectedStrAll + ansi.DefaultBg
		assert.Equal(t, expected, result)
	})

	t.Run("should apply 8-bit background color with value 255 correctly", func(t *testing.T) {
		result := Bg8Bitf(255, "%s %d", testInputStr, testInputInt)
		expected := "\x1b[48;5;255m" + expectedStrAll + ansi.DefaultBg
		assert.Equal(t, expected, result)
	})

	t.Run("should return plain text when color value is greater than 255", func(t *testing.T) {
		result := Bg8Bitf(256, "%s %d", testInputStr, testInputInt)
		assert.Equal(t, expectedStrAll, result)
	})

	t.Run("should return plain text when color value is negative", func(t *testing.T) {
		result := Bg8Bitf(-1, "%s %d", testInputStr, testInputInt)
		assert.Equal(t, expectedStrAll, result)
	})
}
