package prettyprint

import (
	"testing"

	"github.com/engmtcdrm/go-ansi"
	"github.com/stretchr/testify/assert"
)

// Tests for [Bold] function.
func Test_Bold(t *testing.T) {
	expected := ansi.Bold + inputStr + ansi.ResetIntensity
	result := Bold(inputStr)
	assert.Equal(t, expected, result)
}

// Tests for [Boldf] function.
func Test_Boldf(t *testing.T) {
	expected := ansi.Bold + expectedStrAll + ansi.ResetIntensity
	result := Boldf("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

// Tests for [Dim] function.
func Test_Dim(t *testing.T) {
	expected := ansi.Dim + inputStr + ansi.ResetIntensity
	result := Dim(inputStr)
	assert.Equal(t, expected, result)
}

// Tests for [Dimf] function.
func Test_Dimf(t *testing.T) {
	expected := ansi.Dim + expectedStrAll + ansi.ResetIntensity
	result := Dimf("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

// Tests for [DoubleUnderline] function.
func Test_DoubleUnderline(t *testing.T) {
	expected := ansi.DoubleUnderline + inputStr + ansi.ResetUnderline
	result := DoubleUnderline(inputStr)
	assert.Equal(t, expected, result)
}

// Tests for [DoubleUnderlinef] function.
func Test_DoubleUnderlinef(t *testing.T) {
	expected := ansi.DoubleUnderline + expectedStrAll + ansi.ResetUnderline
	result := DoubleUnderlinef("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

// Tests for [Italic] function.
func Test_Italic(t *testing.T) {
	expected := ansi.Italic + inputStr + ansi.ResetItalic
	result := Italic(inputStr)
	assert.Equal(t, expected, result)
}

// Tests for [Italicf] function.
func Test_Italicf(t *testing.T) {
	expected := ansi.Italic + expectedStrAll + ansi.ResetItalic
	result := Italicf("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

// Tests for [Reverse] function.
func Test_Reverse(t *testing.T) {
	expected := ansi.Reverse + inputStr + ansi.ResetReverse
	result := Reverse(inputStr)
	assert.Equal(t, expected, result)
}

// Tests for [Reversef] function.
func Test_Reversef(t *testing.T) {
	expected := ansi.Reverse + expectedStrAll + ansi.ResetReverse
	result := Reversef("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

// Tests for [Strike] function.
func Test_Strike(t *testing.T) {
	expected := ansi.Strike + inputStr + ansi.ResetStrike
	result := Strike(inputStr)
	assert.Equal(t, expected, result)
}

// Tests for [Strikef] function.
func Test_Strikef(t *testing.T) {
	expected := ansi.Strike + expectedStrAll + ansi.ResetStrike
	result := Strikef("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

// Tests for [Underline] function.
func Test_Underline(t *testing.T) {
	expected := ansi.Underline + inputStr + ansi.ResetUnderline
	result := Underline(inputStr)
	assert.Equal(t, expected, result)
}

// Tests for [Underlinef] function.
func Test_Underlinef(t *testing.T) {
	expected := ansi.Underline + expectedStrAll + ansi.ResetUnderline
	result := Underlinef("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}
