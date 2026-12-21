package prettyprint

import (
	"strconv"
	"strings"
)

// hexToInt converts an unsigned hexadecimal number from 0 to 255 to an integer.
// Returns -1 if the input is not a valid unsigned hexadecimal number from 0 to
// 255.
func hexToInt(hex string) int {
	val, err := strconv.ParseUint(hex, 16, 8)
	if err != nil {
		return -1
	}

	return int(val)
}

// hexToRGB converts a hexadecimal color string to its red, green, and blue
// components. Returns -1 for each component if the input is not a valid
// hexadecimal color. Only 3-digit and 6-digit hexadecimal colors are supported.
// The leading '#' character is optional.
func hexToRGB(hex string) (r, g, b int) {
	hex = strings.TrimPrefix(hex, "#")

	if len(hex) != 3 && len(hex) != 6 {
		return -1, -1, -1
	}

	if len(hex) == 3 {
		var expanded strings.Builder

		for _, c := range hex {
			expanded.WriteRune(c)
			expanded.WriteRune(c)
		}

		hex = expanded.String()
	}

	r, g, b = hexToInt(hex[0:2]), hexToInt(hex[2:4]), hexToInt(hex[4:6])

	if r == -1 || g == -1 || b == -1 {
		return -1, -1, -1
	}

	return r, g, b
}
