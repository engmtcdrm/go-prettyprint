package prettyprint

import (
	"testing"

	"github.com/engmtcdrm/go-ansi"
	"github.com/stretchr/testify/assert"
)

// Tests for [BlackBg] function.
func Test_BlackBg(t *testing.T) {
	expected := ansi.BlackBg + testInputStr + ansi.DefaultBg
	result := BlackBg(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [BlackBgf] function.
func Test_BlackBgf(t *testing.T) {
	expected := ansi.BlackBg + expectedStrAll + ansi.DefaultBg
	result := BlackBgf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [BlueBg] function.
func Test_BlueBg(t *testing.T) {
	expected := ansi.BlueBg + testInputStr + ansi.DefaultBg
	result := BlueBg(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [BlueBgf] function.
func Test_BlueBgf(t *testing.T) {
	expected := ansi.BlueBg + expectedStrAll + ansi.DefaultBg
	result := BlueBgf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [CyanBg] function.
func Test_CyanBg(t *testing.T) {
	expected := ansi.CyanBg + testInputStr + ansi.DefaultBg
	result := CyanBg(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [CyanBgf] function.
func Test_CyanBgf(t *testing.T) {
	expected := ansi.CyanBg + expectedStrAll + ansi.DefaultBg
	result := CyanBgf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [GreenBg] function.
func Test_GreenBg(t *testing.T) {
	expected := ansi.GreenBg + testInputStr + ansi.DefaultBg
	result := GreenBg(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [GreenBgf] function.
func Test_GreenBgf(t *testing.T) {
	expected := ansi.GreenBg + expectedStrAll + ansi.DefaultBg
	result := GreenBgf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [MagentaBg] function.
func Test_MagentaBg(t *testing.T) {
	expected := ansi.MagentaBg + testInputStr + ansi.DefaultBg
	result := MagentaBg(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [MagentaBgf] function.
func Test_MagentaBgf(t *testing.T) {
	expected := ansi.MagentaBg + expectedStrAll + ansi.DefaultBg
	result := MagentaBgf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [RedBg] function.
func Test_RedBg(t *testing.T) {
	expected := ansi.RedBg + testInputStr + ansi.DefaultBg
	result := RedBg(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [RedBgf] function.
func Test_RedBgf(t *testing.T) {
	expected := ansi.RedBg + expectedStrAll + ansi.DefaultBg
	result := RedBgf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [WhiteBg] function.
func Test_WhiteBg(t *testing.T) {
	expected := ansi.WhiteBg + testInputStr + ansi.DefaultBg
	result := WhiteBg(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [WhiteBgf] function.
func Test_WhiteBgf(t *testing.T) {
	expected := ansi.WhiteBg + expectedStrAll + ansi.DefaultBg
	result := WhiteBgf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [YellowBg] function.
func Test_YellowBg(t *testing.T) {
	expected := ansi.YellowBg + testInputStr + ansi.DefaultBg
	result := YellowBg(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [YellowBgf] function.
func Test_YellowBgf(t *testing.T) {
	expected := ansi.YellowBg + expectedStrAll + ansi.DefaultBg
	result := YellowBgf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}
