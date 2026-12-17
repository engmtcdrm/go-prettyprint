package prettyprint

import (
	"testing"

	"github.com/engmtcdrm/go-ansi"
	"github.com/stretchr/testify/assert"
)

// Tests for [IntenseBlack] function.
func Test_IntenseBlack(t *testing.T) {
	expected := ansi.IntenseBlack + testInputStr + ansi.Default
	result := IntenseBlack(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseBlackf] function.
func Test_IntenseBlackf(t *testing.T) {
	expected := ansi.IntenseBlack + expectedStrAll + ansi.Default
	result := IntenseBlackf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseBlue] function.
func Test_IntenseBlue(t *testing.T) {
	expected := ansi.IntenseBlue + testInputStr + ansi.Default
	result := IntenseBlue(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseBluef] function.
func Test_IntenseBluef(t *testing.T) {
	expected := ansi.IntenseBlue + expectedStrAll + ansi.Default
	result := IntenseBluef("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseCyan] function.
func Test_IntenseCyan(t *testing.T) {
	expected := ansi.IntenseCyan + testInputStr + ansi.Default
	result := IntenseCyan(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseCyanf] function.
func Test_IntenseCyanf(t *testing.T) {
	expected := ansi.IntenseCyan + expectedStrAll + ansi.Default
	result := IntenseCyanf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseGreen] function.
func Test_IntenseGreen(t *testing.T) {
	expected := ansi.IntenseGreen + testInputStr + ansi.Default
	result := IntenseGreen(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseGreenf] function.
func Test_IntenseGreenf(t *testing.T) {
	expected := ansi.IntenseGreen + expectedStrAll + ansi.Default
	result := IntenseGreenf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseMagenta] function.
func Test_IntenseMagenta(t *testing.T) {
	expected := ansi.IntenseMagenta + testInputStr + ansi.Default
	result := IntenseMagenta(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseMagentaf] function.
func Test_IntenseMagentaf(t *testing.T) {
	expected := ansi.IntenseMagenta + expectedStrAll + ansi.Default
	result := IntenseMagentaf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseRed] function.
func Test_IntenseRed(t *testing.T) {
	expected := ansi.IntenseRed + testInputStr + ansi.Default
	result := IntenseRed(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseRedf] function.
func Test_IntenseRedf(t *testing.T) {
	expected := ansi.IntenseRed + expectedStrAll + ansi.Default
	result := IntenseRedf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseWhite] function.
func Test_IntenseWhite(t *testing.T) {
	expected := ansi.IntenseWhite + testInputStr + ansi.Default
	result := IntenseWhite(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseWhitef] function.
func Test_IntenseWhitef(t *testing.T) {
	expected := ansi.IntenseWhite + expectedStrAll + ansi.Default
	result := IntenseWhitef("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseYellow] function.
func Test_IntenseYellow(t *testing.T) {
	expected := ansi.IntenseYellow + testInputStr + ansi.Default
	result := IntenseYellow(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseYellowf] function.
func Test_IntenseYellowf(t *testing.T) {
	expected := ansi.IntenseYellow + expectedStrAll + ansi.Default
	result := IntenseYellowf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}
