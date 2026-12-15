package prettyprint

import (
	"testing"

	"github.com/engmtcdrm/go-ansi"
	"github.com/stretchr/testify/assert"
)

func TestBlackBg(t *testing.T) {
	expected := ansi.BlackBg + inputStr + ansi.DefaultBg
	result := BlackBg(inputStr)
	assert.Equal(t, expected, result)
}

func TestBlackBgf(t *testing.T) {
	expected := ansi.BlackBg + expectedStrAll + ansi.DefaultBg
	result := BlackBgf("test %d", 123)
	assert.Equal(t, expected, result)
}

func TestRedBg(t *testing.T) {
	expected := ansi.RedBg + inputStr + ansi.DefaultBg
	result := RedBg(inputStr)
	assert.Equal(t, expected, result)
}

func TestRedBgf(t *testing.T) {
	expected := ansi.RedBg + expectedStrAll + ansi.DefaultBg
	result := RedBgf("test %d", 123)
	assert.Equal(t, expected, result)
}

func TestGreenBg(t *testing.T) {
	expected := ansi.GreenBg + inputStr + ansi.DefaultBg
	result := GreenBg(inputStr)
	assert.Equal(t, expected, result)
}

func TestGreenBgf(t *testing.T) {
	expected := ansi.GreenBg + expectedStrAll + ansi.DefaultBg
	result := GreenBgf("test %d", 123)
	assert.Equal(t, expected, result)
}

func TestYellowBg(t *testing.T) {
	expected := ansi.YellowBg + inputStr + ansi.DefaultBg
	result := YellowBg(inputStr)
	assert.Equal(t, expected, result)
}

func TestYellowBgf(t *testing.T) {
	expected := ansi.YellowBg + expectedStrAll + ansi.DefaultBg
	result := YellowBgf("test %d", 123)
	assert.Equal(t, expected, result)
}

func TestBlueBg(t *testing.T) {
	expected := ansi.BlueBg + inputStr + ansi.DefaultBg
	result := BlueBg(inputStr)
	assert.Equal(t, expected, result)
}

func TestBlueBgf(t *testing.T) {
	expected := ansi.BlueBg + expectedStrAll + ansi.DefaultBg
	result := BlueBgf("test %d", 123)
	assert.Equal(t, expected, result)
}

func TestMagentaBg(t *testing.T) {
	expected := ansi.MagentaBg + inputStr + ansi.DefaultBg
	result := MagentaBg(inputStr)
	assert.Equal(t, expected, result)
}

func TestMagentaBgf(t *testing.T) {
	expected := ansi.MagentaBg + expectedStrAll + ansi.DefaultBg
	result := MagentaBgf("test %d", 123)
	assert.Equal(t, expected, result)
}

func TestCyanBg(t *testing.T) {
	expected := ansi.CyanBg + inputStr + ansi.DefaultBg
	result := CyanBg(inputStr)
	assert.Equal(t, expected, result)
}

func TestCyanBgf(t *testing.T) {
	expected := ansi.CyanBg + expectedStrAll + ansi.DefaultBg
	result := CyanBgf("test %d", 123)
	assert.Equal(t, expected, result)
}
func TestWhiteBg(t *testing.T) {
	expected := ansi.WhiteBg + inputStr + ansi.DefaultBg
	result := WhiteBg(inputStr)
	assert.Equal(t, expected, result)
}

func TestWhiteBgf(t *testing.T) {
	expected := ansi.WhiteBg + expectedStrAll + ansi.DefaultBg
	result := WhiteBgf("test %d", 123)
	assert.Equal(t, expected, result)
}

func TestIntenseBlackBg(t *testing.T) {
	expected := ansi.IntenseBlackBg + inputStr + ansi.DefaultBg
	result := IntenseBlackBg(inputStr)
	assert.Equal(t, expected, result)
}

func TestIntenseBlackBgf(t *testing.T) {
	expected := ansi.IntenseBlackBg + expectedStrAll + ansi.DefaultBg
	result := IntenseBlackBgf("test %d", 123)
	assert.Equal(t, expected, result)
}

func TestIntenseRedBg(t *testing.T) {
	expected := ansi.IntenseRedBg + inputStr + ansi.DefaultBg
	result := IntenseRedBg(inputStr)
	assert.Equal(t, expected, result)
}

func TestIntenseRedBgf(t *testing.T) {
	expected := ansi.IntenseRedBg + expectedStrAll + ansi.DefaultBg
	result := IntenseRedBgf("test %d", 123)
	assert.Equal(t, expected, result)
}

func TestIntenseGreenBg(t *testing.T) {
	expected := ansi.IntenseGreenBg + inputStr + ansi.DefaultBg
	result := IntenseGreenBg(inputStr)
	assert.Equal(t, expected, result)
}

func TestIntenseGreenBgf(t *testing.T) {
	expected := ansi.IntenseGreenBg + expectedStrAll + ansi.DefaultBg
	result := IntenseGreenBgf("test %d", 123)
	assert.Equal(t, expected, result)
}

func TestIntenseYellowBg(t *testing.T) {
	expected := ansi.IntenseYellowBg + inputStr + ansi.DefaultBg
	result := IntenseYellowBg(inputStr)
	assert.Equal(t, expected, result)
}

func TestIntenseYellowBgf(t *testing.T) {
	expected := ansi.IntenseYellowBg + expectedStrAll + ansi.DefaultBg
	result := IntenseYellowBgf("test %d", 123)
	assert.Equal(t, expected, result)
}

func TestIntenseBlueBg(t *testing.T) {
	expected := ansi.IntenseBlueBg + inputStr + ansi.DefaultBg
	result := IntenseBlueBg(inputStr)
	assert.Equal(t, expected, result)
}

func TestIntenseBlueBgf(t *testing.T) {
	expected := ansi.IntenseBlueBg + expectedStrAll + ansi.DefaultBg
	result := IntenseBlueBgf("test %d", 123)
	assert.Equal(t, expected, result)
}

func TestIntenseMagentaBg(t *testing.T) {
	expected := ansi.IntenseMagentaBg + inputStr + ansi.DefaultBg
	result := IntenseMagentaBg(inputStr)
	assert.Equal(t, expected, result)
}

func TestIntenseMagentaBgf(t *testing.T) {
	expected := ansi.IntenseMagentaBg + expectedStrAll + ansi.DefaultBg
	result := IntenseMagentaBgf("test %d", 123)
	assert.Equal(t, expected, result)
}

func TestIntenseCyanBg(t *testing.T) {
	expected := ansi.IntenseCyanBg + inputStr + ansi.DefaultBg
	result := IntenseCyanBg(inputStr)
	assert.Equal(t, expected, result)
}

func TestIntenseCyanBgf(t *testing.T) {
	expected := ansi.IntenseCyanBg + expectedStrAll + ansi.DefaultBg
	result := IntenseCyanBgf("test %d", 123)
	assert.Equal(t, expected, result)
}

func TestIntenseWhiteBg(t *testing.T) {
	expected := ansi.IntenseWhiteBg + inputStr + ansi.DefaultBg
	result := IntenseWhiteBg(inputStr)
	assert.Equal(t, expected, result)
}

func TestIntenseWhiteBgf(t *testing.T) {
	expected := ansi.IntenseWhiteBg + expectedStrAll + ansi.DefaultBg
	result := IntenseWhiteBgf("test %d", 123)
	assert.Equal(t, expected, result)
}

func TestBg8Bit(t *testing.T) {
	expected := "\x1b[48;5;42m" + inputStr + ansi.DefaultBg
	result := Bg8Bit(42, inputStr)
	assert.Equal(t, expected, result)
}

func TestBg8Bitf(t *testing.T) {
	expected := "\x1b[48;5;42m" + expectedStrAll + ansi.DefaultBg
	result := Bg8Bitf(42, "test %d", 123)
	assert.Equal(t, expected, result)
}

func TestBg24Bit(t *testing.T) {
	expected := "\x1b[48;2;255;128;64m" + inputStr + ansi.DefaultBg
	result := Bg24Bit(255, 128, 64, inputStr)
	assert.Equal(t, expected, result)
}

func TestBg24Bitf(t *testing.T) {
	expected := "\x1b[48;2;255;128;64m" + expectedStrAll + ansi.DefaultBg
	result := Bg24Bitf(255, 128, 64, "test %d", 123)
	assert.Equal(t, expected, result)
}

func TestBg8BitInvalidColor(t *testing.T) {
	// Test with color value > 255 (should return plain text)
	result := Bg8Bit(256, inputStr)
	assert.Equal(t, "test", result)

	// Test with negative color value (should return plain text)
	result = Bg8Bit(-1, inputStr)
	assert.Equal(t, "test", result)
}

func TestBg8BitfInvalidColor(t *testing.T) {
	// Test with color value > 255 (should return plain text)
	result := Bg8Bitf(256, "test %d", 123)
	assert.Equal(t, "test 123", result)

	// Test with negative color value (should return plain text)
	result = Bg8Bitf(-1, "test %d", 123)
	assert.Equal(t, "test 123", result)
}

func TestBg24BitInvalidColor(t *testing.T) {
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

func TestBg24BitfInvalidColor(t *testing.T) {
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

func TestBg8BitBoundaryValues(t *testing.T) {
	// Test with color value 0 (should work)
	result := Bg8Bit(0, inputStr)
	expected := "\x1b[48;5;0m" + inputStr + ansi.DefaultBg
	assert.Equal(t, expected, result)

	// Test with color value 255 (should work)
	result = Bg8Bit(255, inputStr)
	expected = "\x1b[48;5;255m" + inputStr + ansi.DefaultBg
	assert.Equal(t, expected, result)
}

func TestBg24BitBoundaryValues(t *testing.T) {
	// Test with all values 0 (should work)
	result := Bg24Bit(0, 0, 0, inputStr)
	expected := "\x1b[48;2;0;0;0m" + inputStr + ansi.DefaultBg
	assert.Equal(t, expected, result)

	// Test with all values 255 (should work)
	result = Bg24Bit(255, 255, 255, inputStr)
	expected = "\x1b[48;2;255;255;255m" + inputStr + ansi.DefaultBg
	assert.Equal(t, expected, result)
}
