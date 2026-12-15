package prettyprint_test

import (
	"testing"

	"github.com/engmtcdrm/go-ansi"
	"github.com/engmtcdrm/go-prettyprint"
	"github.com/stretchr/testify/assert"
)

// Tests for [Bold] function.
func Test_Bold(t *testing.T) {
	expected := ansi.Bold + "test" + ansi.ResetIntensity
	result := prettyprint.Bold("test")
	assert.Equal(t, expected, result)
}

// Tests for [Boldf] function.
func Test_Boldf(t *testing.T) {
	expected := ansi.Bold + "test 123" + ansi.ResetIntensity
	result := prettyprint.Boldf("test %d", 123)
	assert.Equal(t, expected, result)
}

// Tests for [Dim] function.
func Test_Dim(t *testing.T) {
	expected := ansi.Dim + "test" + ansi.ResetIntensity
	result := prettyprint.Dim("test")
	assert.Equal(t, expected, result)
}

// Tests for [Dimf] function.
func Test_Dimf(t *testing.T) {
	expected := ansi.Dim + "test 123" + ansi.ResetIntensity
	result := prettyprint.Dimf("test %d", 123)
	assert.Equal(t, expected, result)
}

// Tests for [DoubleUnderline] function.
func Test_DoubleUnderline(t *testing.T) {
	expected := ansi.DoubleUnderline + "test" + ansi.ResetUnderline
	result := prettyprint.DoubleUnderline("test")
	assert.Equal(t, expected, result)
}

// Tests for [DoubleUnderlinef] function.
func Test_DoubleUnderlinef(t *testing.T) {
	expected := ansi.DoubleUnderline + "test 123" + ansi.ResetUnderline
	result := prettyprint.DoubleUnderlinef("test %d", 123)
	assert.Equal(t, expected, result)
}

// Tests for [Format] function.
func Test_Format(t *testing.T) {
	// Test with no formatting functions
	result := prettyprint.Format("test")
	assert.Equal(t, "test", result)

	// Test with single formatting function
	result = prettyprint.Format("test", prettyprint.Bold)
	expected := ansi.Bold + "test" + ansi.ResetIntensity
	assert.Equal(t, expected, result)

	// Test with multiple formatting functions
	result = prettyprint.Format("test", prettyprint.Bold, prettyprint.Red)
	// This should apply Bold first, then Red to the result
	expected = ansi.Bold + ansi.Red + "test" + ansi.Default + ansi.ResetIntensity
	assert.Equal(t, expected, result)
}

// Tests for [Italic] function.
func Test_Italic(t *testing.T) {
	expected := ansi.Italic + "test" + ansi.ResetItalic
	result := prettyprint.Italic("test")
	assert.Equal(t, expected, result)
}

// Tests for [Italicf] function.
func Test_Italicf(t *testing.T) {
	expected := ansi.Italic + "test 123" + ansi.ResetItalic
	result := prettyprint.Italicf("test %d", 123)
	assert.Equal(t, expected, result)
}

// Tests for [Reverse] function.
func Test_Reverse(t *testing.T) {
	expected := ansi.Reverse + "test" + ansi.ResetReverse
	result := prettyprint.Reverse("test")
	assert.Equal(t, expected, result)
}

// Tests for [Reversef] function.
func Test_Reversef(t *testing.T) {
	expected := ansi.Reverse + "test 123" + ansi.ResetReverse
	result := prettyprint.Reversef("test %d", 123)
	assert.Equal(t, expected, result)
}

// Tests for [Strike] function.
func Test_Strike(t *testing.T) {
	expected := ansi.Strike + "test" + ansi.ResetStrike
	result := prettyprint.Strike("test")
	assert.Equal(t, expected, result)
}

// Tests for [Strikef] function.
func Test_Strikef(t *testing.T) {
	expected := ansi.Strike + "test 123" + ansi.ResetStrike
	result := prettyprint.Strikef("test %d", 123)
	assert.Equal(t, expected, result)
}

// Tests for [Underline] function.
func Test_Underline(t *testing.T) {
	expected := ansi.Underline + "test" + ansi.ResetUnderline
	result := prettyprint.Underline("test")
	assert.Equal(t, expected, result)
}

// Tests for [Underlinef] function.
func Test_Underlinef(t *testing.T) {
	expected := ansi.Underline + "test 123" + ansi.ResetUnderline
	result := prettyprint.Underlinef("test %d", 123)
	assert.Equal(t, expected, result)
}
