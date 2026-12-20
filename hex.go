package prettyprint

import (
	"strconv"
	"strings"
)

// hexToInt converts a hexadecimal string to an integer. Returns -1 if the input
// is not a valid hexadecimal number.
func hexToInt(hex string) int {
	val, err := strconv.ParseInt(hex, 16, 0)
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

	return hexToInt(hex[0:2]), hexToInt(hex[2:4]), hexToInt(hex[4:6])
}
