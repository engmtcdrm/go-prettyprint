package prettyprint

import (
	"testing"

	"github.com/engmtcdrm/go-ansi/v2"
	"github.com/stretchr/testify/assert"
)

// Tests for [Bold] function.
func Test_Bold(t *testing.T) {
	expected := ansi.Bold + testInputStr + ansi.ResetIntensity
	result := Bold(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [Boldf] function.
func Test_Boldf(t *testing.T) {
	expected := ansi.Bold + expectedStrAll + ansi.ResetIntensity
	result := Boldf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [Dim] function.
func Test_Dim(t *testing.T) {
	expected := ansi.Dim + testInputStr + ansi.ResetIntensity
	result := Dim(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [Dimf] function.
func Test_Dimf(t *testing.T) {
	expected := ansi.Dim + expectedStrAll + ansi.ResetIntensity
	result := Dimf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [DoubleUnderline] function.
func Test_DoubleUnderline(t *testing.T) {
	expected := ansi.DoubleUnderline + testInputStr + ansi.ResetUnderline
	result := DoubleUnderline(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [DoubleUnderlinef] function.
func Test_DoubleUnderlinef(t *testing.T) {
	expected := ansi.DoubleUnderline + expectedStrAll + ansi.ResetUnderline
	result := DoubleUnderlinef("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [Italic] function.
func Test_Italic(t *testing.T) {
	expected := ansi.Italic + testInputStr + ansi.ResetItalic
	result := Italic(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [Italicf] function.
func Test_Italicf(t *testing.T) {
	expected := ansi.Italic + expectedStrAll + ansi.ResetItalic
	result := Italicf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [Reverse] function.
func Test_Reverse(t *testing.T) {
	expected := ansi.Reverse + testInputStr + ansi.ResetReverse
	result := Reverse(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [Reversef] function.
func Test_Reversef(t *testing.T) {
	expected := ansi.Reverse + expectedStrAll + ansi.ResetReverse
	result := Reversef("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [Strike] function.
func Test_Strike(t *testing.T) {
	expected := ansi.Strike + testInputStr + ansi.ResetStrike
	result := Strike(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [Strikef] function.
func Test_Strikef(t *testing.T) {
	expected := ansi.Strike + expectedStrAll + ansi.ResetStrike
	result := Strikef("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [Underline] function.
func Test_Underline(t *testing.T) {
	expected := ansi.Underline + testInputStr + ansi.ResetUnderline
	result := Underline(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [Underlinef] function.
func Test_Underlinef(t *testing.T) {
	expected := ansi.Underline + expectedStrAll + ansi.ResetUnderline
	result := Underlinef("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}
