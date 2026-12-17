package prettyprint

import (
	"testing"

	"github.com/engmtcdrm/go-ansi"
	"github.com/stretchr/testify/assert"
)

// Tests for [BlackBg] function.
func Test_BlackBg(t *testing.T) {
	expected := ansi.BlackBg + inputStr + ansi.DefaultBg
	result := BlackBg(inputStr)
	assert.Equal(t, expected, result)
}

// Tests for [BlackBgf] function.
func Test_BlackBgf(t *testing.T) {
	expected := ansi.BlackBg + expectedStrAll + ansi.DefaultBg
	result := BlackBgf("test %d", 123)
	assert.Equal(t, expected, result)
}

// Tests for [RedBg] function.
func Test_RedBg(t *testing.T) {
	expected := ansi.RedBg + inputStr + ansi.DefaultBg
	result := RedBg(inputStr)
	assert.Equal(t, expected, result)
}

// Tests for [RedBgf] function.
func Test_RedBgf(t *testing.T) {
	expected := ansi.RedBg + expectedStrAll + ansi.DefaultBg
	result := RedBgf("test %d", 123)
	assert.Equal(t, expected, result)
}

// Tests for [GreenBg] function.
func Test_GreenBg(t *testing.T) {
	expected := ansi.GreenBg + inputStr + ansi.DefaultBg
	result := GreenBg(inputStr)
	assert.Equal(t, expected, result)
}

// Tests for [GreenBgf] function.
func Test_GreenBgf(t *testing.T) {
	expected := ansi.GreenBg + expectedStrAll + ansi.DefaultBg
	result := GreenBgf("test %d", 123)
	assert.Equal(t, expected, result)
}

// Tests for [YellowBg] function.
func Test_YellowBg(t *testing.T) {
	expected := ansi.YellowBg + inputStr + ansi.DefaultBg
	result := YellowBg(inputStr)
	assert.Equal(t, expected, result)
}

// Tests for [YellowBgf] function.
func Test_YellowBgf(t *testing.T) {
	expected := ansi.YellowBg + expectedStrAll + ansi.DefaultBg
	result := YellowBgf("test %d", 123)
	assert.Equal(t, expected, result)
}

// Tests for [BlueBg] function.
func Test_BlueBg(t *testing.T) {
	expected := ansi.BlueBg + inputStr + ansi.DefaultBg
	result := BlueBg(inputStr)
	assert.Equal(t, expected, result)
}

// Tests for [BlueBgf] function.
func Test_BlueBgf(t *testing.T) {
	expected := ansi.BlueBg + expectedStrAll + ansi.DefaultBg
	result := BlueBgf("test %d", 123)
	assert.Equal(t, expected, result)
}

// Tests for [MagentaBg] function.
func Test_MagentaBg(t *testing.T) {
	expected := ansi.MagentaBg + inputStr + ansi.DefaultBg
	result := MagentaBg(inputStr)
	assert.Equal(t, expected, result)
}

// Tests for [MagentaBgf] function.
func Test_MagentaBgf(t *testing.T) {
	expected := ansi.MagentaBg + expectedStrAll + ansi.DefaultBg
	result := MagentaBgf("test %d", 123)
	assert.Equal(t, expected, result)
}

// Tests for [CyanBg] function.
func Test_CyanBg(t *testing.T) {
	expected := ansi.CyanBg + inputStr + ansi.DefaultBg
	result := CyanBg(inputStr)
	assert.Equal(t, expected, result)
}

// Tests for [CyanBgf] function.
func Test_CyanBgf(t *testing.T) {
	expected := ansi.CyanBg + expectedStrAll + ansi.DefaultBg
	result := CyanBgf("test %d", 123)
	assert.Equal(t, expected, result)
}

// Tests for [WhiteBg] function.
func Test_WhiteBg(t *testing.T) {
	expected := ansi.WhiteBg + inputStr + ansi.DefaultBg
	result := WhiteBg(inputStr)
	assert.Equal(t, expected, result)
}

// Tests for [WhiteBgf] function.
func Test_WhiteBgf(t *testing.T) {
	expected := ansi.WhiteBg + expectedStrAll + ansi.DefaultBg
	result := WhiteBgf("test %d", 123)
	assert.Equal(t, expected, result)
}
