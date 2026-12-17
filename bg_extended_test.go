package prettyprint

import (
	"testing"

	"github.com/engmtcdrm/go-ansi"
	"github.com/stretchr/testify/assert"
)

// Tests for [Bg24Bit] function.
func Test_Bg24Bit(t *testing.T) {
	t.Run("should apply 24-bit background color correctly", func(t *testing.T) {
		expected := "\x1b[48;2;255;128;64m" + inputStr + ansi.DefaultBg
		result := Bg24Bit(255, 128, 64, inputStr)
		assert.Equal(t, expected, result)
	})

	t.Run("should apply 24-bit background color with all zeros correctly", func(t *testing.T) {
		result := Bg24Bit(0, 0, 0, inputStr)
		expected := "\x1b[48;2;0;0;0m" + inputStr + ansi.DefaultBg
		assert.Equal(t, expected, result)
	})

	t.Run("should apply 24-bit background color with all 255s correctly", func(t *testing.T) {
		result := Bg24Bit(255, 255, 255, inputStr)
		expected := "\x1b[48;2;255;255;255m" + inputStr + ansi.DefaultBg
		assert.Equal(t, expected, result)
	})

	t.Run("should return plain text when R is greater than 255", func(t *testing.T) {
		result := Bg24Bit(256, 128, 64, inputStr)
		assert.Equal(t, inputStr, result)
	})
	t.Run("should return plain text when G is greater than 255", func(t *testing.T) {
		result := Bg24Bit(255, 256, 64, inputStr)
		assert.Equal(t, inputStr, result)
	})

	t.Run("should return plain text when B is greater than 255", func(t *testing.T) {
		result := Bg24Bit(255, 128, 256, inputStr)
		assert.Equal(t, inputStr, result)
	})

	t.Run("should return plain text when R is negative", func(t *testing.T) {
		result := Bg24Bit(-1, 128, 64, inputStr)
		assert.Equal(t, inputStr, result)
	})

	t.Run("should return plain text when G is negative", func(t *testing.T) {
		result := Bg24Bit(255, -1, 64, inputStr)
		assert.Equal(t, inputStr, result)
	})

	t.Run("should return plain text when B is negative", func(t *testing.T) {
		result := Bg24Bit(255, 128, -1, inputStr)
		assert.Equal(t, inputStr, result)
	})
}

// Tests for [Bg24Bitf] function.
func Test_Bg24Bitf(t *testing.T) {
	t.Run("should apply 24-bit background color correctly with formatted string", func(t *testing.T) {
		expected := "\x1b[48;2;255;128;64m" + expectedStrAll + ansi.DefaultBg
		result := Bg24Bitf(255, 128, 64, "%s %d", inputStr, inputInt)
		assert.Equal(t, expected, result)
	})

	t.Run("should apply 24-bit background color with all zeros correctly", func(t *testing.T) {
		result := Bg24Bitf(0, 0, 0, "%s %d", inputStr, inputInt)
		expected := "\x1b[48;2;0;0;0m" + expectedStrAll + ansi.DefaultBg
		assert.Equal(t, expected, result)
	})

	t.Run("should apply 24-bit background color with all 255s correctly", func(t *testing.T) {
		result := Bg24Bitf(255, 255, 255, "%s %d", inputStr, inputInt)
		expected := "\x1b[48;2;255;255;255m" + expectedStrAll + ansi.DefaultBg
		assert.Equal(t, expected, result)
	})

	t.Run("should return plain text when R is greater than 255", func(t *testing.T) {
		result := Bg24Bitf(256, 128, 64, "%s %d", inputStr, inputInt)
		assert.Equal(t, expectedStrAll, result)
	})

	t.Run("should return plain text when G is greater than 255", func(t *testing.T) {
		result := Bg24Bitf(255, 256, 64, "%s %d", inputStr, inputInt)
		assert.Equal(t, expectedStrAll, result)
	})

	t.Run("should return plain text when B is greater than 255", func(t *testing.T) {
		result := Bg24Bitf(255, 128, 256, "%s %d", inputStr, inputInt)
		assert.Equal(t, expectedStrAll, result)
	})

	t.Run("should return plain text when R is negative", func(t *testing.T) {
		result := Bg24Bitf(-1, 128, 64, "%s %d", inputStr, inputInt)
		assert.Equal(t, expectedStrAll, result)
	})

	t.Run("should return plain text when G is negative", func(t *testing.T) {
		result := Bg24Bitf(255, -1, 64, "%s %d", inputStr, inputInt)
		assert.Equal(t, expectedStrAll, result)
	})

	t.Run("should return plain text when B is negative", func(t *testing.T) {
		result := Bg24Bitf(255, 128, -1, "%s %d", inputStr, inputInt)
		assert.Equal(t, expectedStrAll, result)
	})
}

// Tests for [Bg8Bit] function.
func Test_Bg8Bit(t *testing.T) {
	t.Run("should apply 8-bit background color correctly", func(t *testing.T) {
		expected := "\x1b[48;5;42m" + inputStr + ansi.DefaultBg
		result := Bg8Bit(42, inputStr)
		assert.Equal(t, expected, result)
	})

	t.Run("should apply 8-bit background color with value 0 correctly", func(t *testing.T) {
		result := Bg8Bit(0, inputStr)
		expected := "\x1b[48;5;0m" + inputStr + ansi.DefaultBg
		assert.Equal(t, expected, result)
	})

	t.Run("should apply 8-bit background color with value 255 correctly", func(t *testing.T) {
		result := Bg8Bit(255, inputStr)
		expected := "\x1b[48;5;255m" + inputStr + ansi.DefaultBg
		assert.Equal(t, expected, result)
	})

	t.Run("should return plain text when color value is greater than 255", func(t *testing.T) {
		result := Bg8Bit(256, inputStr)
		assert.Equal(t, inputStr, result)
	})

	t.Run("should return plain text when color value is negative", func(t *testing.T) {
		result := Bg8Bit(-1, inputStr)
		assert.Equal(t, inputStr, result)
	})
}

// Tests for [Bg8Bitf] function.
func Test_Bg8Bitf(t *testing.T) {
	t.Run("should apply 8-bit background color correctly with formatted string", func(t *testing.T) {
		expected := "\x1b[48;5;42m" + expectedStrAll + ansi.DefaultBg
		result := Bg8Bitf(42, "%s %d", inputStr, inputInt)
		assert.Equal(t, expected, result)
	})

	t.Run("should apply 8-bit background color with value 0 correctly", func(t *testing.T) {
		result := Bg8Bitf(0, "%s %d", inputStr, inputInt)
		expected := "\x1b[48;5;0m" + expectedStrAll + ansi.DefaultBg
		assert.Equal(t, expected, result)
	})

	t.Run("should apply 8-bit background color with value 255 correctly", func(t *testing.T) {
		result := Bg8Bitf(255, "%s %d", inputStr, inputInt)
		expected := "\x1b[48;5;255m" + expectedStrAll + ansi.DefaultBg
		assert.Equal(t, expected, result)
	})

	t.Run("should return plain text when color value is greater than 255", func(t *testing.T) {
		result := Bg8Bitf(256, "%s %d", inputStr, inputInt)
		assert.Equal(t, expectedStrAll, result)
	})

	t.Run("should return plain text when color value is negative", func(t *testing.T) {
		result := Bg8Bitf(-1, "%s %d", inputStr, inputInt)
		assert.Equal(t, expectedStrAll, result)
	})
}
