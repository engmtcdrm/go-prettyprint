package prettyprint

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/engmtcdrm/go-ansi"
	"github.com/stretchr/testify/assert"
)

const (
	testInputInt = 123
	testInputStr = "test"
)

// expectedStrAll is the expected formatted string combining [testInputStr] and
// [testInputInt] separated by a space.
var expectedStrAll = fmt.Sprintf("%s %d", testInputStr, testInputInt)

// test24Bit is a helper function to test 24-bit color functions for both
// foreground and background colors.
func test24Bit(t *testing.T, isForeground bool, funcToTest func(r int, g int, b int, a ...any) string) {
	t.Helper()

	var testType string
	var colorPrefix string
	var resetANSI string

	if isForeground {
		testType = "foreground"
		colorPrefix = ansi.CSI + "38;2;"
		resetANSI = ansi.Default
	} else {
		testType = "background"
		colorPrefix = ansi.CSI + "48;2;"
		resetANSI = ansi.DefaultBg
	}

	t.Run(fmt.Sprintf("should apply 24-bit %s color correctly", testType), func(t *testing.T) {
		const r, g, b = 255, 128, 64

		expected := colorPrefix + strconv.Itoa(r) + ";" + strconv.Itoa(g) + ";" + strconv.Itoa(b) + "m" + testInputStr + resetANSI
		result := funcToTest(r, g, b, testInputStr)
		assert.Equal(t, expected, result)
	})

	t.Run(fmt.Sprintf("should apply 24-bit %s color with all zeros correctly", testType), func(t *testing.T) {
		const r, g, b = 0, 0, 0

		expected := colorPrefix + strconv.Itoa(r) + ";" + strconv.Itoa(g) + ";" + strconv.Itoa(b) + "m" + testInputStr + resetANSI
		result := funcToTest(r, g, b, testInputStr)
		assert.Equal(t, expected, result)
	})

	t.Run(fmt.Sprintf("should apply 24-bit %s color with all values of 255 correctly", testType), func(t *testing.T) {
		const r, g, b = 255, 255, 255

		expected := colorPrefix + strconv.Itoa(r) + ";" + strconv.Itoa(g) + ";" + strconv.Itoa(b) + "m" + testInputStr + resetANSI
		result := funcToTest(r, g, b, testInputStr)
		assert.Equal(t, expected, result)
	})

	t.Run(fmt.Sprintf("should return plain text when R value is greater than 255 for %s color", testType), func(t *testing.T) {
		result := funcToTest(256, 128, 64, testInputStr)
		assert.Equal(t, testInputStr, result)
	})

	t.Run(fmt.Sprintf("should return plain text when G value is greater than 255 for %s color", testType), func(t *testing.T) {
		result := funcToTest(255, 256, 64, testInputStr)
		assert.Equal(t, testInputStr, result)
	})

	t.Run(fmt.Sprintf("should return plain text when B value is greater than 255 for %s color", testType), func(t *testing.T) {
		result := funcToTest(255, 128, 256, testInputStr)
		assert.Equal(t, testInputStr, result)
	})

	t.Run(fmt.Sprintf("should return plain text when R value is negative for %s color", testType), func(t *testing.T) {
		result := funcToTest(-1, 128, 64, testInputStr)
		assert.Equal(t, testInputStr, result)
	})

	t.Run(fmt.Sprintf("should return plain text when G value is negative for %s color", testType), func(t *testing.T) {
		result := funcToTest(255, -1, 64, testInputStr)
		assert.Equal(t, testInputStr, result)
	})

	t.Run(fmt.Sprintf("should return plain text when B value is negative for %s color", testType), func(t *testing.T) {
		result := funcToTest(255, 128, -1, testInputStr)
		assert.Equal(t, testInputStr, result)
	})
}

// test24Bitf is a helper function to test 24-bit color functions with formatted
// strings for both foreground and background colors.
func test24Bitf(t *testing.T, isForeground bool, funcToTest func(r int, g int, b int, format string, a ...any) string) {
	t.Helper()

	var testType string
	var colorPrefix string
	var resetANSI string

	if isForeground {
		testType = "foreground"
		colorPrefix = ansi.CSI + "38;2;"
		resetANSI = ansi.Default
	} else {
		testType = "background"
		colorPrefix = ansi.CSI + "48;2;"
		resetANSI = ansi.DefaultBg
	}

	t.Run(fmt.Sprintf("should apply 24-bit %s color correctly with formatted string", testType), func(t *testing.T) {
		const r, g, b = 255, 128, 64

		expected := colorPrefix + strconv.Itoa(r) + ";" + strconv.Itoa(g) + ";" + strconv.Itoa(b) + "m" + expectedStrAll + resetANSI
		result := funcToTest(r, g, b, "%s %d", testInputStr, testInputInt)
		assert.Equal(t, expected, result)
	})

	t.Run(fmt.Sprintf("should apply 24-bit %s color with all zeros correctly", testType), func(t *testing.T) {
		const r, g, b = 0, 0, 0

		expected := colorPrefix + strconv.Itoa(r) + ";" + strconv.Itoa(g) + ";" + strconv.Itoa(b) + "m" + expectedStrAll + resetANSI
		result := funcToTest(r, g, b, "%s %d", testInputStr, testInputInt)
		assert.Equal(t, expected, result)
	})

	t.Run(fmt.Sprintf("should apply 24-bit %s color with all values of 255 correctly", testType), func(t *testing.T) {
		const r, g, b = 255, 255, 255

		expected := colorPrefix + strconv.Itoa(r) + ";" + strconv.Itoa(g) + ";" + strconv.Itoa(b) + "m" + expectedStrAll + resetANSI
		result := funcToTest(r, g, b, "%s %d", testInputStr, testInputInt)
		assert.Equal(t, expected, result)
	})

	t.Run(fmt.Sprintf("should return plain text when R value is greater than 255 for %s color", testType), func(t *testing.T) {
		result := funcToTest(256, 128, 64, "%s %d", testInputStr, testInputInt)
		assert.Equal(t, expectedStrAll, result)
	})

	t.Run(fmt.Sprintf("should return plain text when G value is greater than 255 for %s color", testType), func(t *testing.T) {
		result := funcToTest(255, 256, 64, "%s %d", testInputStr, testInputInt)
		assert.Equal(t, expectedStrAll, result)
	})

	t.Run(fmt.Sprintf("should return plain text when B value is greater than 255 for %s color", testType), func(t *testing.T) {
		result := funcToTest(255, 128, 256, "%s %d", testInputStr, testInputInt)
		assert.Equal(t, expectedStrAll, result)
	})

	t.Run(fmt.Sprintf("should return plain text when R value is negative for %s color", testType), func(t *testing.T) {
		result := funcToTest(-1, 128, 64, "%s %d", testInputStr, testInputInt)
		assert.Equal(t, expectedStrAll, result)
	})

	t.Run(fmt.Sprintf("should return plain text when G value is negative for %s color", testType), func(t *testing.T) {
		result := funcToTest(255, -1, 64, "%s %d", testInputStr, testInputInt)
		assert.Equal(t, expectedStrAll, result)
	})

	t.Run(fmt.Sprintf("should return plain text when B value is negative for %s color", testType), func(t *testing.T) {
		result := funcToTest(255, 128, -1, "%s %d", testInputStr, testInputInt)
		assert.Equal(t, expectedStrAll, result)
	})
}

func test8Bit(t *testing.T, isForeground bool, funcToTest func(color int, a ...any) string) {
	t.Helper()

	var testType string
	var colorPrefix string
	var resetANSI string

	if isForeground {
		testType = "foreground"
		colorPrefix = ansi.CSI + "38;5;"
		resetANSI = ansi.Default
	} else {
		testType = "background"
		colorPrefix = ansi.CSI + "48;5;"
		resetANSI = ansi.DefaultBg
	}

	t.Run(fmt.Sprintf("should apply 8-bit %s color correctly", testType), func(t *testing.T) {
		const color = 42

		expected := colorPrefix + strconv.Itoa(color) + "m" + testInputStr + resetANSI
		result := funcToTest(color, testInputStr)
		assert.Equal(t, expected, result)
	})

	t.Run(fmt.Sprintf("should apply 8-bit %s color with value 0 correctly", testType), func(t *testing.T) {
		const color = 0

		expected := colorPrefix + strconv.Itoa(color) + "m" + testInputStr + resetANSI
		result := funcToTest(color, testInputStr)
		assert.Equal(t, expected, result)
	})

	t.Run(fmt.Sprintf("should apply 8-bit %s color with value 255 correctly", testType), func(t *testing.T) {
		const color = 255

		expected := colorPrefix + strconv.Itoa(color) + "m" + testInputStr + resetANSI
		result := funcToTest(color, testInputStr)
		assert.Equal(t, expected, result)
	})
	t.Run(fmt.Sprintf("should return plain text when %s color value is greater than 255", testType), func(t *testing.T) {
		result := funcToTest(256, testInputStr)
		assert.Equal(t, testInputStr, result)
	})

	t.Run(fmt.Sprintf("should return plain text when %s color value is negative", testType), func(t *testing.T) {
		result := funcToTest(-1, testInputStr)
		assert.Equal(t, testInputStr, result)
	})
}

func test8Bitf(t *testing.T, isForeground bool, funcToTest func(color int, format string, a ...any) string) {
	t.Helper()

	var testType string
	var colorPrefix string
	var resetANSI string

	if isForeground {
		testType = "foreground"
		colorPrefix = ansi.CSI + "38;5;"
		resetANSI = ansi.Default
	} else {
		testType = "background"
		colorPrefix = ansi.CSI + "48;5;"
		resetANSI = ansi.DefaultBg
	}

	t.Run(fmt.Sprintf("should apply 8-bit %s color correctly with formatted string", testType), func(t *testing.T) {
		const color = 42

		expected := colorPrefix + strconv.Itoa(color) + "m" + expectedStrAll + resetANSI
		result := funcToTest(color, "%s %d", testInputStr, testInputInt)
		assert.Equal(t, expected, result)
	})

	t.Run(fmt.Sprintf("should apply 8-bit %s color with value 0 correctly with formatted string", testType), func(t *testing.T) {
		const color = 0

		expected := colorPrefix + strconv.Itoa(color) + "m" + expectedStrAll + resetANSI
		result := funcToTest(color, "%s %d", testInputStr, testInputInt)
		assert.Equal(t, expected, result)
	})

	t.Run(fmt.Sprintf("should apply 8-bit %s color with value 255 correctly with formatted string", testType), func(t *testing.T) {
		const color = 255

		expected := colorPrefix + strconv.Itoa(color) + "m" + expectedStrAll + resetANSI
		result := funcToTest(color, "%s %d", testInputStr, testInputInt)
		assert.Equal(t, expected, result)
	})

	t.Run(fmt.Sprintf("should return plain text when %s color value is greater than 255 with formatted string", testType), func(t *testing.T) {
		result := funcToTest(256, "%s %d", testInputStr, testInputInt)
		assert.Equal(t, expectedStrAll, result)
	})

	t.Run(fmt.Sprintf("should return plain text when %s color value is negative with formatted string", testType), func(t *testing.T) {
		result := funcToTest(-1, "%s %d", testInputStr, testInputInt)
		assert.Equal(t, expectedStrAll, result)
	})
}
