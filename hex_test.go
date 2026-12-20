package prettyprint

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Tests for [hexToInt] function.
func Test_hexToInt(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{"should return 0 when 00", "00", 0},
		{"should return 15 when 0f", "0f", 15},
		{"should return 15 when 0F", "0F", 15},
		{"should return 240 when f0", "f0", 240},
		{"should return 255 when ff", "ff", 255},
		{"should return -1 when empty string", "", -1},
		{"should return -1 when invalid hex", "xz", -1},
		{"should return -1 when invalid hex of +1", "+1", -1},
		{"should return -1 when invalid hex of -0", "-0", -1},
		{"should return -1 when invalid hex of +f", "+f", -1},
		{"should return -1 when hash only", "#", -1},
		{"should return -1 when first character is not hex", "g0", -1},
		{"should return -1 when second character is not hex", "0g", -1},
		{"should return -1 when value is greater than 255", "100", -1},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := hexToInt(test.input)
			assert.Equal(t, test.expected, result)
		})
	}
}

// Tests for [hexToRGB] function.
func Test_hexToRGB(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected [3]int
	}{
		{"should return 0,0,0 when #000000", "#000000", [3]int{0, 0, 0}},
		{"should return 0,0,0 when #000", "#000", [3]int{0, 0, 0}},
		{"should return 0,0,0 when 000000", "000000", [3]int{0, 0, 0}},
		{"should return 0,0,0 when 000", "000", [3]int{0, 0, 0}},
		{"should return 255,255,255 when #ffffff", "#ffffff", [3]int{255, 255, 255}},
		{"should return 255,255,255 when #fff", "#fff", [3]int{255, 255, 255}},
		{"should return 255,255,255 when #FFFFFF", "#FFFFFF", [3]int{255, 255, 255}},
		{"should return 255,0,0 when #ff0000", "#ff0000", [3]int{255, 0, 0}},
		{"should return 0,255,0 when #00ff00", "#00ff00", [3]int{0, 255, 0}},
		{"should return 0,0,255 when #0000ff", "#0000ff", [3]int{0, 0, 255}},
		{"should return 17,34,51 when #123", "#123", [3]int{17, 34, 51}},
		{"should return -1,-1,-1 when invalid hex", "xz", [3]int{-1, -1, -1}},
		{"should return -1,-1,-1 when invalid hex of #+1+1+1", "#+1+1+1", [3]int{-1, -1, -1}},
		{"should return -1,-1,-1 when invalid hex of #-0-0-0", "#-0-0-0", [3]int{-1, -1, -1}},
		{"should return -1,-1,-1 when invalid hex of #+f+1-0", "#+f+1-0", [3]int{-1, -1, -1}},
		{"should return -1,-1,-1 when empty string", "", [3]int{-1, -1, -1}},
		{"should return -1,-1,-1 when hash only", "#", [3]int{-1, -1, -1}},
		{"should return -1,-1,-1 when too short #12", "#12", [3]int{-1, -1, -1}},
		{"should return -1,-1,-1 when length is 4 #1234", "#1234", [3]int{-1, -1, -1}},
		{"should return -1,-1,-1 when length is 5 #12345", "#12345", [3]int{-1, -1, -1}},
		{"should return -1,-1,-1 when too long #1234567", "#1234567", [3]int{-1, -1, -1}},
		{"should return -1,-1,-1 when non-hex 3-digit #ggg", "#ggg", [3]int{-1, -1, -1}},
		{"should return -1,-1,-1 when non-hex 6-digit #gggggg", "#gggggg", [3]int{-1, -1, -1}},
		{"should return -1 for only the invalid component when #12345g", "#12345g", [3]int{18, 52, -1}},
		{"should return -1 for only the invalid component when #ff+1ff", "#ff+1ff", [3]int{255, -1, 255}},
		{"should return -1,-1,-1 when multiple leading hashes ##fff", "##fff", [3]int{-1, -1, -1}},
		{"should return -1,-1,-1 when non-ASCII characters #ééé", "#ééé", [3]int{-1, -1, -1}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			r, g, b := hexToRGB(test.input)
			assert.Equal(t, test.expected[0], r)
			assert.Equal(t, test.expected[1], g)
			assert.Equal(t, test.expected[2], b)
		})
	}
}
