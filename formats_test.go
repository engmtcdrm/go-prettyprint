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

// Tests for [wrap] function.
func Test_wrap(t *testing.T) {
	t.Run("should wrap plain text", func(t *testing.T) {
		expected := ansi.Red + testInputStr + ansi.Default
		result := wrap(ansi.Red, ansi.Default, testInputStr)
		assert.Equal(t, expected, result)
	})

	t.Run("should wrap empty text", func(t *testing.T) {
		expected := ansi.Bold + ansi.ResetIntensity
		result := wrap(ansi.Bold, ansi.ResetIntensity, "")
		assert.Equal(t, expected, result)
	})

	t.Run("should restore bold after nested dim resets intensity", func(t *testing.T) {
		expected := ansi.Bold + "before " + ansi.Dim + "inner" +
			ansi.ResetIntensity + ansi.Bold + " after" + ansi.ResetIntensity
		input := "before " + Dim("inner") + " after"
		result := wrap(ansi.Bold, ansi.ResetIntensity, input)
		assert.Equal(t, expected, result)
	})

	t.Run("should restore dim after nested bold resets intensity", func(t *testing.T) {
		expected := ansi.Dim + "before " + ansi.Bold + "inner" +
			ansi.ResetIntensity + ansi.Dim + " after" + ansi.ResetIntensity
		input := "before " + Bold("inner") + " after"
		result := wrap(ansi.Dim, ansi.ResetIntensity, input)
		assert.Equal(t, expected, result)
	})

	t.Run("should preserve unrelated resets in nested styles", func(t *testing.T) {
		expected := ansi.Bold + "before " + ansi.Red + "inner" +
			ansi.Default + " after" + ansi.ResetIntensity
		input := "before " + Red("inner") + " after"
		result := wrap(ansi.Bold, ansi.ResetIntensity, input)
		assert.Equal(t, expected, result)
	})

	t.Run("should restore outer color after nested color", func(t *testing.T) {
		expected := ansi.Red + "before " + ansi.Blue + "inner" +
			ansi.Default + ansi.Red + " after" + ansi.Default
		input := "before " + Blue("inner") + " after"
		result := wrap(ansi.Red, ansi.Default, input)
		assert.Equal(t, expected, result)
	})

	t.Run("should restore style after every reset including at boundaries", func(t *testing.T) {
		expected := ansi.Bold + ansi.ResetIntensity + ansi.Bold + "middle" +
			ansi.ResetIntensity + ansi.Bold + ansi.ResetIntensity
		input := ansi.ResetIntensity + "middle" + ansi.ResetIntensity + ansi.ResetIntensity
		result := wrap(ansi.Bold, ansi.ResetIntensity, input)
		assert.Equal(t, expected, result)
	})

	t.Run("should restore style when ansi.Reset exists within the text", func(t *testing.T) {
		expected := ansi.Bold + ansi.Red + "before " + ansi.Reset + ansi.Bold + "after" + ansi.Reset
		input := ansi.Red + "before " + ansi.Reset + "after"
		result := wrap(ansi.Bold, ansi.Reset, input)
		assert.Equal(t, expected, result)
	})

	t.Run("should handle text ending with the end sequence", func(t *testing.T) {
		expected := ansi.Bold + "text" + ansi.ResetIntensity
		input := "text" + ansi.ResetIntensity
		result := wrap(ansi.Bold, ansi.ResetIntensity, input)
		assert.Equal(t, expected, result)
	})

	t.Run("should handle text starting with the start sequence", func(t *testing.T) {
		expected := ansi.Bold + "text" + ansi.ResetIntensity
		input := ansi.Bold + "text" + ansi.ResetIntensity
		result := wrap(ansi.Bold, ansi.ResetIntensity, input)
		assert.Equal(t, expected, result)
	})

	t.Run("should restore style after ansi.Reset when end is a different sequence", func(t *testing.T) {
		expected := ansi.Red + "before " + ansi.Reset + ansi.Red + "after" + ansi.Default
		input := "before " + ansi.Reset + "after"
		result := wrap(ansi.Red, ansi.Default, input)
		assert.Equal(t, expected, result)
	})
}
