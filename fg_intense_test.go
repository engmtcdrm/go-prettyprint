package prettyprint

import (
	"testing"

	"github.com/engmtcdrm/go-ansi"
	"github.com/stretchr/testify/assert"
)

// Tests for [IntenseBlack] function.
func Test_IntenseBlack(t *testing.T) {
	expected := ansi.IntenseBlack + inputStr + ansi.Default
	result := IntenseBlack(inputStr)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseBlackf] function.
func Test_IntenseBlackf(t *testing.T) {
	expected := ansi.IntenseBlack + expectedStrAll + ansi.Default
	result := IntenseBlackf("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseRed] function.
func Test_IntenseRed(t *testing.T) {
	expected := ansi.IntenseRed + inputStr + ansi.Default
	result := IntenseRed(inputStr)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseRedf] function.
func Test_IntenseRedf(t *testing.T) {
	expected := ansi.IntenseRed + expectedStrAll + ansi.Default
	result := IntenseRedf("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseGreen] function.
func Test_IntenseGreen(t *testing.T) {
	expected := ansi.IntenseGreen + inputStr + ansi.Default
	result := IntenseGreen(inputStr)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseGreenf] function.
func Test_IntenseGreenf(t *testing.T) {
	expected := ansi.IntenseGreen + expectedStrAll + ansi.Default
	result := IntenseGreenf("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseYellow] function.
func Test_IntenseYellow(t *testing.T) {
	expected := ansi.IntenseYellow + inputStr + ansi.Default
	result := IntenseYellow(inputStr)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseYellowf] function.
func Test_IntenseYellowf(t *testing.T) {
	expected := ansi.IntenseYellow + expectedStrAll + ansi.Default
	result := IntenseYellowf("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseBlue] function.
func Test_IntenseBlue(t *testing.T) {
	expected := ansi.IntenseBlue + inputStr + ansi.Default
	result := IntenseBlue(inputStr)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseBluef] function.
func Test_IntenseBluef(t *testing.T) {
	expected := ansi.IntenseBlue + expectedStrAll + ansi.Default
	result := IntenseBluef("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseMagenta] function.
func Test_IntenseMagenta(t *testing.T) {
	expected := ansi.IntenseMagenta + inputStr + ansi.Default
	result := IntenseMagenta(inputStr)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseMagentaf] function.
func Test_IntenseMagentaf(t *testing.T) {
	expected := ansi.IntenseMagenta + expectedStrAll + ansi.Default
	result := IntenseMagentaf("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseCyan] function.
func Test_IntenseCyan(t *testing.T) {
	expected := ansi.IntenseCyan + inputStr + ansi.Default
	result := IntenseCyan(inputStr)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseCyanf] function.
func Test_IntenseCyanf(t *testing.T) {
	expected := ansi.IntenseCyan + expectedStrAll + ansi.Default
	result := IntenseCyanf("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseWhite] function.
func Test_IntenseWhite(t *testing.T) {
	expected := ansi.IntenseWhite + inputStr + ansi.Default
	result := IntenseWhite(inputStr)
	assert.Equal(t, expected, result)
}

// Tests for [IntenseWhitef] function.
func Test_IntenseWhitef(t *testing.T) {
	expected := ansi.IntenseWhite + expectedStrAll + ansi.Default
	result := IntenseWhitef("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}
