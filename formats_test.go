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

// Tests for nesting styles through exported functions.
func Test_Nesting(t *testing.T) {
	t.Run("should restore Bold after nested Dim", func(t *testing.T) {
		expected := ansi.Bold + ansi.Dim + testInputStr + ansi.ResetIntensity + ansi.Bold + testInputStr + ansi.ResetIntensity
		results := Bold(Dim(testInputStr) + testInputStr)
		assert.Equal(t, expected, results)
	})

	t.Run("should restore Dim after nested Bold", func(t *testing.T) {
		expected := ansi.Dim + ansi.Bold + testInputStr + ansi.ResetIntensity + ansi.Dim + testInputStr + ansi.ResetIntensity
		results := Dim(Bold(testInputStr) + testInputStr)
		assert.Equal(t, expected, results)
	})

	t.Run("should restore Underline after nested DoubleUnderline", func(t *testing.T) {
		expected := ansi.Underline + ansi.DoubleUnderline + testInputStr + ansi.ResetUnderline + ansi.Underline + testInputStr + ansi.ResetUnderline
		results := Underline(DoubleUnderline(testInputStr) + testInputStr)
		assert.Equal(t, expected, results)
	})

	t.Run("should restore Red after nested Green", func(t *testing.T) {
		expected := ansi.Red + testInputStr + ansi.Green + testInputStr + ansi.Default + ansi.Red + testInputStr + ansi.Default
		results := Red(testInputStr + Green(testInputStr) + testInputStr)
		assert.Equal(t, expected, results)
	})

	t.Run("should restore RedBg after nested GreenBg", func(t *testing.T) {
		expected := ansi.RedBg + testInputStr + ansi.GreenBg + testInputStr + ansi.DefaultBg + ansi.RedBg + testInputStr + ansi.DefaultBg
		results := RedBg(testInputStr + GreenBg(testInputStr) + testInputStr)
		assert.Equal(t, expected, results)
	})

	t.Run("should not restore style when nested style ends the text", func(t *testing.T) {
		expected := ansi.Bold + ansi.Dim + testInputStr + ansi.ResetIntensity
		results := Bold(Dim(testInputStr))
		assert.Equal(t, expected, results)
	})

	t.Run("should keep unrelated styles independent", func(t *testing.T) {
		expected := ansi.Bold + ansi.Red + testInputStr + ansi.Default + testInputStr + ansi.ResetIntensity
		results := Bold(Red(testInputStr) + testInputStr)
		assert.Equal(t, expected, results)
	})

	t.Run("should restore style after a full reset within the text", func(t *testing.T) {
		expected := ansi.Red + testInputStr + ansi.Reset + ansi.Red + testInputStr + ansi.Default
		results := Red(testInputStr + ansi.Reset + testInputStr)
		assert.Equal(t, expected, results)
	})

	t.Run("should nest styles applied with Format", func(t *testing.T) {
		expectedIntensity := ansi.Bold + ansi.Dim + testInputStr + ansi.ResetIntensity
		intensityResults := Format(testInputStr, Bold, Dim)
		assert.Equal(t, expectedIntensity, intensityResults)

		expectedUnderline := ansi.Underline + ansi.DoubleUnderline + testInputStr + ansi.ResetUnderline
		underlineResults := Format(testInputStr, Underline, DoubleUnderline)
		assert.Equal(t, expectedUnderline, underlineResults)
	})

	t.Run("should not emit a full reset for nested styles", func(t *testing.T) {
		result := Bold(Dim(testInputStr) + Red(testInputStr) + Underline(testInputStr) + RedBg(testInputStr))
		assert.NotContains(t, result, ansi.Reset)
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
