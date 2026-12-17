package prettyprint

import (
	"fmt"
	"testing"

	"github.com/engmtcdrm/go-ansi"
	"github.com/stretchr/testify/assert"
)

const (
	inputStr = "test"
	inputInt = 123
)

var expectedStrAll = fmt.Sprintf("%s %d", inputStr, inputInt)

// Tests for [Black] function.
func Test_Black(t *testing.T) {
	expected := ansi.Black + inputStr + ansi.Default
	result := Black(inputStr)
	assert.Equal(t, expected, result)
}

// Tests for [Blackf] function.
func Test_Blackf(t *testing.T) {
	expected := ansi.Black + expectedStrAll + ansi.Default
	result := Blackf("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

// Tests for [Blue] function.
func Test_Blue(t *testing.T) {
	expected := ansi.Blue + inputStr + ansi.Default
	result := Blue("test")
	assert.Equal(t, expected, result)
}

// Tests for [Bluef] function.
func Test_Bluef(t *testing.T) {
	expected := ansi.Blue + expectedStrAll + ansi.Default
	result := Bluef("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

// Tests for [Cyan] function.
func Test_Cyan(t *testing.T) {
	expected := ansi.Cyan + inputStr + ansi.Default
	result := Cyan("test")
	assert.Equal(t, expected, result)
}

// Tests for [Cyanf] function.
func Test_Cyanf(t *testing.T) {
	expected := ansi.Cyan + expectedStrAll + ansi.Default
	result := Cyanf("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

// Tests for [Green] function.
func Test_Green(t *testing.T) {
	expected := ansi.Green + inputStr + ansi.Default
	result := Green(inputStr)
	assert.Equal(t, expected, result)
}

// Tests for [Greenf] function.
func Test_Greenf(t *testing.T) {
	expected := ansi.Green + expectedStrAll + ansi.Default
	result := Greenf("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

// Tests for [Magenta] function.
func Test_Magenta(t *testing.T) {
	expected := ansi.Magenta + inputStr + ansi.Default
	result := Magenta("test")
	assert.Equal(t, expected, result)
}

// Tests for [Magentaf] function.
func Test_Magentaf(t *testing.T) {
	expected := ansi.Magenta + expectedStrAll + ansi.Default
	result := Magentaf("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

// Tests for [Red] function.
func Test_Red(t *testing.T) {
	expected := ansi.Red + inputStr + ansi.Default
	result := Red(inputStr)
	assert.Equal(t, expected, result)
}

// Tests for [Redf] function.
func Test_Redf(t *testing.T) {
	expected := ansi.Red + expectedStrAll + ansi.Default
	result := Redf("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

// Tests for [White] function.
func Test_White(t *testing.T) {
	expected := ansi.White + inputStr + ansi.Default
	result := White("test")
	assert.Equal(t, expected, result)
}

// Tests for [Whitef] function.
func Test_Whitef(t *testing.T) {
	expected := ansi.White + expectedStrAll + ansi.Default
	result := Whitef("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}

// Tests for [Yellow] function.
func Test_Yellow(t *testing.T) {
	expected := ansi.Yellow + inputStr + ansi.Default
	result := Yellow("test")
	assert.Equal(t, expected, result)
}

// Tests for [Yellowf] function.
func Test_Yellowf(t *testing.T) {
	expected := ansi.Yellow + expectedStrAll + ansi.Default
	result := Yellowf("%s %d", inputStr, inputInt)
	assert.Equal(t, expected, result)
}
