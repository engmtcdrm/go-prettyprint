package prettyprint

import (
	"testing"

	"github.com/engmtcdrm/go-ansi/v2"
	"github.com/stretchr/testify/assert"
)

// Tests for [IntenseBlackBg] function.
func Test_IntenseBlackBg(t *testing.T) {
	expected := ansi.IntenseBlackBg + testInputStr + ansi.ResetBg
	result := IntenseBlackBg(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseBlackBgf] function.
func Test_IntenseBlackBgf(t *testing.T) {
	expected := ansi.IntenseBlackBg + expectedStrAll + ansi.ResetBg
	result := IntenseBlackBgf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseBlueBg] function.
func Test_IntenseBlueBg(t *testing.T) {
	expected := ansi.IntenseBlueBg + testInputStr + ansi.ResetBg
	result := IntenseBlueBg(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseBlueBgf] function.
func Test_IntenseBlueBgf(t *testing.T) {
	expected := ansi.IntenseBlueBg + expectedStrAll + ansi.ResetBg
	result := IntenseBlueBgf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseCyanBg] function.
func Test_IntenseCyanBg(t *testing.T) {
	expected := ansi.IntenseCyanBg + testInputStr + ansi.ResetBg
	result := IntenseCyanBg(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseCyanBgf] function.
func Test_IntenseCyanBgf(t *testing.T) {
	expected := ansi.IntenseCyanBg + expectedStrAll + ansi.ResetBg
	result := IntenseCyanBgf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseGreenBg] function.
func Test_IntenseGreenBg(t *testing.T) {
	expected := ansi.IntenseGreenBg + testInputStr + ansi.ResetBg
	result := IntenseGreenBg(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseGreenBgf] function.
func Test_IntenseGreenBgf(t *testing.T) {
	expected := ansi.IntenseGreenBg + expectedStrAll + ansi.ResetBg
	result := IntenseGreenBgf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseMagentaBg] function.
func Test_IntenseMagentaBg(t *testing.T) {
	expected := ansi.IntenseMagentaBg + testInputStr + ansi.ResetBg
	result := IntenseMagentaBg(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseMagentaBgf] function.
func Test_IntenseMagentaBgf(t *testing.T) {
	expected := ansi.IntenseMagentaBg + expectedStrAll + ansi.ResetBg
	result := IntenseMagentaBgf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseRedBg] function.
func Test_IntenseRedBg(t *testing.T) {
	expected := ansi.IntenseRedBg + testInputStr + ansi.ResetBg
	result := IntenseRedBg(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseRedBgf] function.
func Test_IntenseRedBgf(t *testing.T) {
	expected := ansi.IntenseRedBg + expectedStrAll + ansi.ResetBg
	result := IntenseRedBgf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseWhiteBg] function.
func Test_IntenseWhiteBg(t *testing.T) {
	expected := ansi.IntenseWhiteBg + testInputStr + ansi.ResetBg
	result := IntenseWhiteBg(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseWhiteBgf] function.
func Test_IntenseWhiteBgf(t *testing.T) {
	expected := ansi.IntenseWhiteBg + expectedStrAll + ansi.ResetBg
	result := IntenseWhiteBgf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseYellowBg] function.
func Test_IntenseYellowBg(t *testing.T) {
	expected := ansi.IntenseYellowBg + testInputStr + ansi.ResetBg
	result := IntenseYellowBg(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseYellowBgf] function.
func Test_IntenseYellowBgf(t *testing.T) {
	expected := ansi.IntenseYellowBg + expectedStrAll + ansi.ResetBg
	result := IntenseYellowBgf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}
