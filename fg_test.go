package prettyprint

import (
	"testing"

	"github.com/engmtcdrm/go-ansi/v2"
	"github.com/stretchr/testify/assert"
)

// Tests for [Black] function.
func Test_Black(t *testing.T) {
	expected := ansi.Black + testInputStr + ansi.ResetFg
	result := Black(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [Blackf] function.
func Test_Blackf(t *testing.T) {
	expected := ansi.Black + expectedStrAll + ansi.ResetFg
	result := Blackf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [Blue] function.
func Test_Blue(t *testing.T) {
	expected := ansi.Blue + testInputStr + ansi.ResetFg
	result := Blue(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [Bluef] function.
func Test_Bluef(t *testing.T) {
	expected := ansi.Blue + expectedStrAll + ansi.ResetFg
	result := Bluef("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [Cyan] function.
func Test_Cyan(t *testing.T) {
	expected := ansi.Cyan + testInputStr + ansi.ResetFg
	result := Cyan(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [Cyanf] function.
func Test_Cyanf(t *testing.T) {
	expected := ansi.Cyan + expectedStrAll + ansi.ResetFg
	result := Cyanf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [Green] function.
func Test_Green(t *testing.T) {
	expected := ansi.Green + testInputStr + ansi.ResetFg
	result := Green(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [Greenf] function.
func Test_Greenf(t *testing.T) {
	expected := ansi.Green + expectedStrAll + ansi.ResetFg
	result := Greenf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [Magenta] function.
func Test_Magenta(t *testing.T) {
	expected := ansi.Magenta + testInputStr + ansi.ResetFg
	result := Magenta(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [Magentaf] function.
func Test_Magentaf(t *testing.T) {
	expected := ansi.Magenta + expectedStrAll + ansi.ResetFg
	result := Magentaf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [Red] function.
func Test_Red(t *testing.T) {
	expected := ansi.Red + testInputStr + ansi.ResetFg
	result := Red(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [Redf] function.
func Test_Redf(t *testing.T) {
	expected := ansi.Red + expectedStrAll + ansi.ResetFg
	result := Redf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [White] function.
func Test_White(t *testing.T) {
	expected := ansi.White + testInputStr + ansi.ResetFg
	result := White(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [Whitef] function.
func Test_Whitef(t *testing.T) {
	expected := ansi.White + expectedStrAll + ansi.ResetFg
	result := Whitef("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [Yellow] function.
func Test_Yellow(t *testing.T) {
	expected := ansi.Yellow + testInputStr + ansi.ResetFg
	result := Yellow(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [Yellowf] function.
func Test_Yellowf(t *testing.T) {
	expected := ansi.Yellow + expectedStrAll + ansi.ResetFg
	result := Yellowf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}
