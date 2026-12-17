package prettyprint

import (
	"testing"

	"github.com/engmtcdrm/go-ansi"
	"github.com/stretchr/testify/assert"
)

// Tests for [IntenseBlackBg] function.
func Test_IntenseBlackBg(t *testing.T) {
	expected := ansi.IntenseBlackBg + testInputStr + ansi.DefaultBg
	result := IntenseBlackBg(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseBlackBgf] function.
func Test_IntenseBlackBgf(t *testing.T) {
	expected := ansi.IntenseBlackBg + expectedStrAll + ansi.DefaultBg
	result := IntenseBlackBgf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseBlueBg] function.
func Test_IntenseBlueBg(t *testing.T) {
	expected := ansi.IntenseBlueBg + testInputStr + ansi.DefaultBg
	result := IntenseBlueBg(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseBlueBgf] function.
func Test_IntenseBlueBgf(t *testing.T) {
	expected := ansi.IntenseBlueBg + expectedStrAll + ansi.DefaultBg
	result := IntenseBlueBgf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseCyanBg] function.
func Test_IntenseCyanBg(t *testing.T) {
	expected := ansi.IntenseCyanBg + testInputStr + ansi.DefaultBg
	result := IntenseCyanBg(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseCyanBgf] function.
func Test_IntenseCyanBgf(t *testing.T) {
	expected := ansi.IntenseCyanBg + expectedStrAll + ansi.DefaultBg
	result := IntenseCyanBgf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseGreenBg] function.
func Test_IntenseGreenBg(t *testing.T) {
	expected := ansi.IntenseGreenBg + testInputStr + ansi.DefaultBg
	result := IntenseGreenBg(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseGreenBgf] function.
func Test_IntenseGreenBgf(t *testing.T) {
	expected := ansi.IntenseGreenBg + expectedStrAll + ansi.DefaultBg
	result := IntenseGreenBgf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseMagentaBg] function.
func Test_IntenseMagentaBg(t *testing.T) {
	expected := ansi.IntenseMagentaBg + testInputStr + ansi.DefaultBg
	result := IntenseMagentaBg(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseMagentaBgf] function.
func Test_IntenseMagentaBgf(t *testing.T) {
	expected := ansi.IntenseMagentaBg + expectedStrAll + ansi.DefaultBg
	result := IntenseMagentaBgf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseRedBg] function.
func Test_IntenseRedBg(t *testing.T) {
	expected := ansi.IntenseRedBg + testInputStr + ansi.DefaultBg
	result := IntenseRedBg(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseRedBgf] function.
func Test_IntenseRedBgf(t *testing.T) {
	expected := ansi.IntenseRedBg + expectedStrAll + ansi.DefaultBg
	result := IntenseRedBgf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseWhiteBg] function.
func Test_IntenseWhiteBg(t *testing.T) {
	expected := ansi.IntenseWhiteBg + testInputStr + ansi.DefaultBg
	result := IntenseWhiteBg(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseWhiteBgf] function.
func Test_IntenseWhiteBgf(t *testing.T) {
	expected := ansi.IntenseWhiteBg + expectedStrAll + ansi.DefaultBg
	result := IntenseWhiteBgf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseYellowBg] function.
func Test_IntenseYellowBg(t *testing.T) {
	expected := ansi.IntenseYellowBg + testInputStr + ansi.DefaultBg
	result := IntenseYellowBg(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseYellowBgf] function.
func Test_IntenseYellowBgf(t *testing.T) {
	expected := ansi.IntenseYellowBg + expectedStrAll + ansi.DefaultBg
	result := IntenseYellowBgf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}
