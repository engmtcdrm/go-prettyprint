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

// set24BitTestVars is a helper function to set up test variables for 24-bit
// color tests. It returns the test type (foreground or background), the color
// prefix, and the ANSI reset code.
func set24BitTestVars(isForeground bool) (testType string, colorPrefix string, resetANSI string) {
	if isForeground {
		testType = "foreground"
		colorPrefix = ansi.CSI + "38;2;"
		resetANSI = ansi.Default
	} else {
		testType = "background"
		colorPrefix = ansi.CSI + "48;2;"
		resetANSI = ansi.DefaultBg
	}

	return testType, colorPrefix, resetANSI
}

// set8BitTestVars is a helper function to set up test variables for 8-bit color
// tests. It returns the test type (foreground or background), the color prefix,
// and the ANSI reset code.
func set8BitTestVars(isForeground bool) (string, string, string) {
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

	return testType, colorPrefix, resetANSI
}

// test24Bit is a helper function to test 24-bit color functions for both
// foreground and background colors.
func test24Bit(t *testing.T, isForeground bool, funcToTest func(r int, g int, b int, a ...any) string) {
	t.Helper()

	testType, colorPrefix, resetANSI := set24BitTestVars(isForeground)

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

	testType, colorPrefix, resetANSI := set24BitTestVars(isForeground)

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

	testType, colorPrefix, resetANSI := set8BitTestVars(isForeground)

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

	testType, colorPrefix, resetANSI := set8BitTestVars(isForeground)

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

func testHex(t *testing.T, isForeground bool, funcToTest func(hex string, a ...any) string) {
	t.Helper()

	testType, colorPrefix, resetANSI := set24BitTestVars(isForeground)

	tests := []struct {
		hex      string
		expected string
	}{
		{"#000000", colorPrefix + "0;0;0m" + testInputStr + resetANSI},
		{"#000", colorPrefix + "0;0;0m" + testInputStr + resetANSI},
		{"000000", colorPrefix + "0;0;0m" + testInputStr + resetANSI},
		{"000", colorPrefix + "0;0;0m" + testInputStr + resetANSI},
		{"#ffffff", colorPrefix + "255;255;255m" + testInputStr + resetANSI},
		{"#fff", colorPrefix + "255;255;255m" + testInputStr + resetANSI},
		{"#FFFFFF", colorPrefix + "255;255;255m" + testInputStr + resetANSI},
		{"#ff0000", colorPrefix + "255;0;0m" + testInputStr + resetANSI},
		{"#00ff00", colorPrefix + "0;255;0m" + testInputStr + resetANSI},
		{"#0000ff", colorPrefix + "0;0;255m" + testInputStr + resetANSI},
		{"#123", colorPrefix + "17;34;51m" + testInputStr + resetANSI},
		{"xz", testInputStr},
		{"#+1+1+1", testInputStr},
		{"#-0-0-0", testInputStr},
		{"#+f+1-0", testInputStr},
		{"", testInputStr},
		{"#", testInputStr},
		{"#12", testInputStr},
		{"#1234", testInputStr},
		{"#12345", testInputStr},
		{"#1234567", testInputStr},
		{"#ggg", testInputStr},
		{"#gggggg", testInputStr},
		{"#12345g", testInputStr},
		{"#ff+1ff", testInputStr},
		{"##fff", testInputStr},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("should apply hex %s color correctly with %s", testType, tt.hex), func(t *testing.T) {
			result := funcToTest(tt.hex, testInputStr)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func testHexf(t *testing.T, isForeground bool, funcToTest func(hex string, format string, a ...any) string) {
	t.Helper()

	testType, colorPrefix, resetANSI := set24BitTestVars(isForeground)

	tests := []struct {
		hex      string
		expected string
	}{
		{"#000000", colorPrefix + "0;0;0m" + expectedStrAll + resetANSI},
		{"#000", colorPrefix + "0;0;0m" + expectedStrAll + resetANSI},
		{"000000", colorPrefix + "0;0;0m" + expectedStrAll + resetANSI},
		{"000", colorPrefix + "0;0;0m" + expectedStrAll + resetANSI},
		{"#ffffff", colorPrefix + "255;255;255m" + expectedStrAll + resetANSI},
		{"#fff", colorPrefix + "255;255;255m" + expectedStrAll + resetANSI},
		{"#FFFFFF", colorPrefix + "255;255;255m" + expectedStrAll + resetANSI},
		{"#ff0000", colorPrefix + "255;0;0m" + expectedStrAll + resetANSI},
		{"#00ff00", colorPrefix + "0;255;0m" + expectedStrAll + resetANSI},
		{"#0000ff", colorPrefix + "0;0;255m" + expectedStrAll + resetANSI},
		{"#123", colorPrefix + "17;34;51m" + expectedStrAll + resetANSI},
		{"xz", expectedStrAll},
		{"#+1+1+1", expectedStrAll},
		{"#-0-0-0", expectedStrAll},
		{"#+f+1-0", expectedStrAll},
		{"", expectedStrAll},
		{"#", expectedStrAll},
		{"#12", expectedStrAll},
		{"#1234", expectedStrAll},
		{"#12345", expectedStrAll},
		{"#1234567", expectedStrAll},
		{"#ggg", expectedStrAll},
		{"#gggggg", expectedStrAll},
		{"#12345g", expectedStrAll},
		{"#ff+1ff", expectedStrAll},
		{"##fff", expectedStrAll},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("should apply hex %s color correctly with %s", testType, tt.hex), func(t *testing.T) {
			result := funcToTest(tt.hex, "%s %d", testInputStr, testInputInt)
			assert.Equal(t, tt.expected, result)
		})
	}
}
