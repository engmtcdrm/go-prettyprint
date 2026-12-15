package prettyprint

import (
	"fmt"
	"testing"

	"github.com/engmtcdrm/go-ansi"
	"github.com/stretchr/testify/assert"
)

const (
	inputStr = "test"
	inputInt = 123
)

var expectedStrAll = fmt.Sprintf("%s %d", inputStr, inputInt)

// Tests for [Black] function.
func Test_Black(t *testing.T) {
	expected := ansi.Black + inputStr + ansi.Default
	result := Black(inputStr)
	assert.Equal(t, expected, result)
}

func TestBlackf(t *testing.T) {
	expected := ansi.Black + expectedStrAll + ansi.Default
	result := Blackf("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

func TestRed(t *testing.T) {
	expected := ansi.Red + inputStr + ansi.Default
	result := Red(inputStr)
	assert.Equal(t, expected, result)
}

func TestRedf(t *testing.T) {
	expected := ansi.Red + expectedStrAll + ansi.Default
	result := Redf("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

func TestGreen(t *testing.T) {
	expected := ansi.Green + inputStr + ansi.Default
	result := Green(inputStr)
	assert.Equal(t, expected, result)
}

func TestGreenf(t *testing.T) {
	expected := ansi.Green + expectedStrAll + ansi.Default
	result := Greenf("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

func TestYellow(t *testing.T) {
	expected := ansi.Yellow + inputStr + ansi.Default
	result := Yellow("test")
	assert.Equal(t, expected, result)
}

func TestYellowf(t *testing.T) {
	expected := ansi.Yellow + expectedStrAll + ansi.Default
	result := Yellowf("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

func TestBlue(t *testing.T) {
	expected := ansi.Blue + inputStr + ansi.Default
	result := Blue("test")
	assert.Equal(t, expected, result)
}

func TestBluef(t *testing.T) {
	expected := ansi.Blue + expectedStrAll + ansi.Default
	result := Bluef("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

func TestMagenta(t *testing.T) {
	expected := ansi.Magenta + inputStr + ansi.Default
	result := Magenta("test")
	assert.Equal(t, expected, result)
}

func TestMagentaf(t *testing.T) {
	expected := ansi.Magenta + expectedStrAll + ansi.Default
	result := Magentaf("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

func TestCyan(t *testing.T) {
	expected := ansi.Cyan + inputStr + ansi.Default
	result := Cyan("test")
	assert.Equal(t, expected, result)
}

func TestCyanf(t *testing.T) {
	expected := ansi.Cyan + expectedStrAll + ansi.Default
	result := Cyanf("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

func TestWhite(t *testing.T) {
	expected := ansi.White + inputStr + ansi.Default
	result := White("test")
	assert.Equal(t, expected, result)
}

func TestWhitef(t *testing.T) {
	expected := ansi.White + expectedStrAll + ansi.Default
	result := Whitef("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

func TestIntenseBlack(t *testing.T) {
	expected := ansi.IntenseBlack + inputStr + ansi.Default
	result := IntenseBlack(inputStr)
	assert.Equal(t, expected, result)
}
func TestIntenseBlackf(t *testing.T) {
	expected := ansi.IntenseBlack + expectedStrAll + ansi.Default
	result := IntenseBlackf("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

func TestIntenseRed(t *testing.T) {
	expected := ansi.IntenseRed + inputStr + ansi.Default
	result := IntenseRed(inputStr)
	assert.Equal(t, expected, result)
}

func TestIntenseRedf(t *testing.T) {
	expected := ansi.IntenseRed + expectedStrAll + ansi.Default
	result := IntenseRedf("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

func TestIntenseGreen(t *testing.T) {
	expected := ansi.IntenseGreen + inputStr + ansi.Default
	result := IntenseGreen(inputStr)
	assert.Equal(t, expected, result)
}

func TestIntenseGreenf(t *testing.T) {
	expected := ansi.IntenseGreen + expectedStrAll + ansi.Default
	result := IntenseGreenf("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

func TestIntenseYellow(t *testing.T) {
	expected := ansi.IntenseYellow + inputStr + ansi.Default
	result := IntenseYellow(inputStr)
	assert.Equal(t, expected, result)
}

func TestIntenseYellowf(t *testing.T) {
	expected := ansi.IntenseYellow + expectedStrAll + ansi.Default
	result := IntenseYellowf("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

func TestIntenseBlue(t *testing.T) {
	expected := ansi.IntenseBlue + inputStr + ansi.Default
	result := IntenseBlue(inputStr)
	assert.Equal(t, expected, result)
}

func TestIntenseBluef(t *testing.T) {
	expected := ansi.IntenseBlue + expectedStrAll + ansi.Default
	result := IntenseBluef("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

func TestIntenseMagenta(t *testing.T) {
	expected := ansi.IntenseMagenta + inputStr + ansi.Default
	result := IntenseMagenta(inputStr)
	assert.Equal(t, expected, result)
}

func TestIntenseMagentaf(t *testing.T) {
	expected := ansi.IntenseMagenta + expectedStrAll + ansi.Default
	result := IntenseMagentaf("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

func TestIntenseCyan(t *testing.T) {
	expected := ansi.IntenseCyan + inputStr + ansi.Default
	result := IntenseCyan(inputStr)
	assert.Equal(t, expected, result)
}

func TestIntenseCyanf(t *testing.T) {
	expected := ansi.IntenseCyan + expectedStrAll + ansi.Default
	result := IntenseCyanf("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

func TestIntenseWhite(t *testing.T) {
	expected := ansi.IntenseWhite + inputStr + ansi.Default
	result := IntenseWhite(inputStr)
	assert.Equal(t, expected, result)
}

func TestIntenseWhitef(t *testing.T) {
	expected := ansi.IntenseWhite + expectedStrAll + ansi.Default
	result := IntenseWhitef("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

func TestFg8Bit(t *testing.T) {
	expected := "\x1b[38;5;42m" + inputStr + ansi.Default
	result := Fg8Bit(42, inputStr)
	assert.Equal(t, expected, result)
}

func TestFg8Bitf(t *testing.T) {
	expected := "\x1b[38;5;42m" + expectedStrAll + ansi.Default
	result := Fg8Bitf(42, "%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

func TestFg24Bit(t *testing.T) {
	expected := "\x1b[38;2;255;128;64m" + inputStr + ansi.Default
	result := Fg24Bit(255, 128, 64, inputStr)
	assert.Equal(t, expected, result)
}

func TestFg24Bitf(t *testing.T) {
	expected := "\x1b[38;2;255;128;64m" + expectedStrAll + ansi.Default
	result := Fg24Bitf(255, 128, 64, "%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

func TestFg8BitInvalidColor(t *testing.T) {
	// Test with color value > 255 (should return plain text)
	result := Fg8Bit(256, "test")
	assert.Equal(t, "test", result)

	// Test with negative color value (should return plain text)
	result = Fg8Bit(-1, "test")
	assert.Equal(t, "test", result)
}

func TestFg8BitfInvalidColor(t *testing.T) {
	// Test with color value > 255 (should return plain text)
	result := Fg8Bitf(256, "test %d", 123)
	assert.Equal(t, "test 123", result)

	// Test with negative color value (should return plain text)
	result = Fg8Bitf(-1, "test %d", 123)
	assert.Equal(t, "test 123", result)
}

func TestFg24BitInvalidColor(t *testing.T) {
	// Test with R value > 255 (should return plain text)
	result := Fg24Bit(256, 128, 64, "test")
	assert.Equal(t, "test", result)

	// Test with G value > 255 (should return plain text)
	result = Fg24Bit(255, 256, 64, "test")
	assert.Equal(t, "test", result)

	// Test with B value > 255 (should return plain text)
	result = Fg24Bit(255, 128, 256, "test")
	assert.Equal(t, "test", result)

	// Test with negative R value (should return plain text)
	result = Fg24Bit(-1, 128, 64, "test")
	assert.Equal(t, "test", result)

	// Test with negative G value (should return plain text)
	result = Fg24Bit(255, -1, 64, "test")
	assert.Equal(t, "test", result)

	// Test with negative B value (should return plain text)
	result = Fg24Bit(255, 128, -1, "test")
	assert.Equal(t, "test", result)
}

func TestFg24BitfInvalidColor(t *testing.T) {
	// Test with R value > 255 (should return plain text)
	result := Fg24Bitf(256, 128, 64, "test %d", 123)
	assert.Equal(t, "test 123", result)

	// Test with G value > 255 (should return plain text)
	result = Fg24Bitf(255, 256, 64, "test %d", 123)
	assert.Equal(t, "test 123", result)

	// Test with B value > 255 (should return plain text)
	result = Fg24Bitf(255, 128, 256, "test %d", 123)
	assert.Equal(t, "test 123", result)

	// Test with negative R value (should return plain text)
	result = Fg24Bitf(-1, 128, 64, "test %d", 123)
	assert.Equal(t, "test 123", result)

	// Test with negative G value (should return plain text)
	result = Fg24Bitf(255, -1, 64, "test %d", 123)
	assert.Equal(t, "test 123", result)

	// Test with negative B value (should return plain text)
	result = Fg24Bitf(255, 128, -1, "test %d", 123)
	assert.Equal(t, "test 123", result)
}

func TestFg8BitBoundaryValues(t *testing.T) {
	// Test with color value 0 (should work)
	result := Fg8Bit(0, "test")
	expected := "\x1b[38;5;0m" + inputStr + ansi.Default
	assert.Equal(t, expected, result)

	// Test with color value 255 (should work)
	result = Fg8Bit(255, "test")
	expected = "\x1b[38;5;255m" + inputStr + ansi.Default
	assert.Equal(t, expected, result)
}

func TestFg24BitBoundaryValues(t *testing.T) {
	// Test with all values 0 (should work)
	result := Fg24Bit(0, 0, 0, "test")
	expected := "\x1b[38;2;0;0;0m" + inputStr + ansi.Default
	assert.Equal(t, expected, result)

	// Test with all values 255 (should work)
	result = Fg24Bit(255, 255, 255, "test")
	expected = "\x1b[38;2;255;255;255m" + inputStr + ansi.Default
	assert.Equal(t, expected, result)
}
