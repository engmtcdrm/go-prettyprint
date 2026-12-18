package prettyprint_test

import (
	"testing"

	"github.com/engmtcdrm/go-prettyprint/v2"
	"github.com/stretchr/testify/assert"
)

// Tests for [prettyprint.Bold] function.
func TestBold(t *testing.T) {
	expected := "\x1b[1mtest\x1b[0m"
	result := prettyprint.Bold("test")
	assert.Equal(t, expected, result)
}

// Tests for [prettyprint.Boldf] function.
func TestBoldf(t *testing.T) {
	expected := "\x1b[1mtest 123\x1b[0m"
	result := prettyprint.Boldf("test %d", 123)
	assert.Equal(t, expected, result)
}

// Tests for [prettyprint.Dim] function.
func TestDim(t *testing.T) {
	expected := "\x1b[2mtest\x1b[0m"
	result := prettyprint.Dim("test")
	assert.Equal(t, expected, result)
}

// Tests for [prettyprint.Dimf] function.
func TestDimf(t *testing.T) {
	expected := "\x1b[2mtest 123\x1b[0m"
	result := prettyprint.Dimf("test %d", 123)
	assert.Equal(t, expected, result)
}

// Tests for [prettyprint.Italic] function.
func TestItalic(t *testing.T) {
	expected := "\x1b[3mtest\x1b[0m"
	result := prettyprint.Italic("test")
	assert.Equal(t, expected, result)
}

// Tests for [prettyprint.Italicf] function.
func TestItalicf(t *testing.T) {
	expected := "\x1b[3mtest 123\x1b[0m"
	result := prettyprint.Italicf("test %d", 123)
	assert.Equal(t, expected, result)
}

// Tests for [prettyprint.Underline] function.
func TestUnderline(t *testing.T) {
	expected := "\x1b[4mtest\x1b[0m"
	result := prettyprint.Underline("test")
	assert.Equal(t, expected, result)
}

// Tests for [prettyprint.Underlinef] function.
func TestUnderlinef(t *testing.T) {
	expected := "\x1b[4mtest 123\x1b[0m"
	result := prettyprint.Underlinef("test %d", 123)
	assert.Equal(t, expected, result)
}

// Tests for [prettyprint.Reverse] function.
func TestReverse(t *testing.T) {
	expected := "\x1b[7mtest\x1b[0m"
	result := prettyprint.Reverse("test")
	assert.Equal(t, expected, result)
}

// Tests for [prettyprint.Reversef] function.
func TestReversef(t *testing.T) {
	expected := "\x1b[7mtest 123\x1b[0m"
	result := prettyprint.Reversef("test %d", 123)
	assert.Equal(t, expected, result)
}

// Tests for [prettyprint.Strike] function.
func TestStrike(t *testing.T) {
	expected := "\x1b[9mtest\x1b[0m"
	result := prettyprint.Strike("test")
	assert.Equal(t, expected, result)
}

// Tests for [prettyprint.Strikef] function.
func TestStrikef(t *testing.T) {
	expected := "\x1b[9mtest 123\x1b[0m"
	result := prettyprint.Strikef("test %d", 123)
	assert.Equal(t, expected, result)
}

// Tests for [prettyprint.DoubleUnderline] function.
func TestDoubleUnderline(t *testing.T) {
	expected := "\x1b[21mtest\x1b[0m"
	result := prettyprint.DoubleUnderline("test")
	assert.Equal(t, expected, result)
}

// Tests for [prettyprint.DoubleUnderlinef] function.
func TestDoubleUnderlinef(t *testing.T) {
	expected := "\x1b[21mtest 123\x1b[0m"
	result := prettyprint.DoubleUnderlinef("test %d", 123)
	assert.Equal(t, expected, result)
}

// Tests for [prettyprint.Format] function.
func TestFormat(t *testing.T) {
	// Test with no formatting functions
	result := prettyprint.Format("test")
	assert.Equal(t, "test", result)

	// Test with single formatting function
	result = prettyprint.Format("test", prettyprint.Bold)
	expected := "\x1b[1mtest\x1b[0m"
	assert.Equal(t, expected, result)

	// Test with multiple formatting functions
	result = prettyprint.Format("test", prettyprint.Bold, prettyprint.Red)
	// This should apply Bold first, then Red to the result
	expected = "\x1b[31m\x1b[1mtest\x1b[0m\x1b[0m"
	assert.Equal(t, expected, result)
}
