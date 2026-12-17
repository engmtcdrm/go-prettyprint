package prettyprint

import (
	"testing"

	"github.com/engmtcdrm/go-ansi"
	"github.com/stretchr/testify/assert"
)

// Tests for [Format] function.
func Test_Format(t *testing.T) {
	t.Run("should return unformatted string when no formatting functions are provided", func(t *testing.T) {
		result := Format(testInputStr)
		assert.Equal(t, testInputStr, result)
	})

	t.Run("should apply single formatting function correctly", func(t *testing.T) {
		result := Format(testInputStr, Bold)
		expected := ansi.Bold + testInputStr + ansi.ResetIntensity
		assert.Equal(t, expected, result)
	})

	t.Run("should apply multiple formatting functions correctly", func(t *testing.T) {
		result := Format(testInputStr, Bold, Red)
		// This should apply Bold first, then Red to the result
		expected := ansi.Bold + ansi.Red + testInputStr + ansi.Default + ansi.ResetIntensity
		assert.Equal(t, expected, result)
	})
}
