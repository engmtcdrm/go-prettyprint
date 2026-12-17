package prettyprint

import (
	"testing"

	"github.com/engmtcdrm/go-ansi"
	"github.com/stretchr/testify/assert"
)

// Tests for [Format] function.
func Test_Format(t *testing.T) {
	// Test with no formatting functions
	result := Format("test")
	assert.Equal(t, "test", result)

	// Test with single formatting function
	result = Format("test", Bold)
	expected := ansi.Bold + "test" + ansi.ResetIntensity
	assert.Equal(t, expected, result)

	// Test with multiple formatting functions
	result = Format("test", Bold, Red)
	// This should apply Bold first, then Red to the result
	expected = ansi.Bold + ansi.Red + "test" + ansi.Default + ansi.ResetIntensity
	assert.Equal(t, expected, result)
}
