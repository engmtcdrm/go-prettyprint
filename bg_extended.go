package prettyprint

import (
	"fmt"

	"github.com/engmtcdrm/go-ansi"
)

// Bg24Bit formats using the default formats for its operands and returns the
// resulting string with a 24-bit background color. Spaces are added between
// operands when neither is a string.
//
// r, g, and b must be between 0 and 255 otherwise no color will be applied.
func Bg24Bit(r int, g int, b int, a ...any) string {
	bgColor := ansi.Background24Bit(r, g, b)

	if bgColor == "" {
		return fmt.Sprint(a...)
	}

	return wrap(bgColor, ansi.DefaultBg, fmt.Sprint(a...))
}

// Bg24Bitf formats according to a format specifier and returns the resulting
// string with a 24-bit background color.
//
// r, g, and b must be between 0 and 255 otherwise no color will be applied.
func Bg24Bitf(r int, g int, b int, format string, a ...any) string {
	bgColor := ansi.Background24Bit(r, g, b)

	if bgColor == "" {
		return fmt.Sprintf(format, a...)
	}

	return wrap(bgColor, ansi.DefaultBg, fmt.Sprintf(format, a...))
}

// Bg8Bit formats using the default formats for its operands and returns the
// resulting string with an 8-bit background color. Spaces are added between
// operands when neither is a string.
//
// color must be between 0 and 255 otherwise no color will be applied.
func Bg8Bit(color int, a ...any) string {
	bgColor := ansi.Background8Bit(color)

	if bgColor == "" {
		return fmt.Sprint(a...)
	}

	return wrap(bgColor, ansi.DefaultBg, fmt.Sprint(a...))
}

// Bg8Bitf formats according to a format specifier and returns the resulting
// string with an 8-bit background color.
//
// color must be between 0 and 255 otherwise no color will be applied.
func Bg8Bitf(color int, format string, a ...any) string {
	bgColor := ansi.Background8Bit(color)

	if bgColor == "" {
		return fmt.Sprintf(format, a...)
	}

	return wrap(bgColor, ansi.DefaultBg, fmt.Sprintf(format, a...))
}

// BgHex formats using the default formats for its operands and returns the
// resulting string with a background color specified by a hex code. Spaces are
// added between operands when neither is a string. If the hex code is invalid,
// no color will be applied. Only 3-digit and 6-digit hexadecimal colors are
// supported. The leading '#' character is optional.
func BgHex(hex string, a ...any) string {
	r, g, b := hexToRGB(hex)

	return Bg24Bit(r, g, b, a...)
}

// BgHexf formats according to a format specifier and returns the resulting
// string with a background color specified by a hex code. If the hex code is
// invalid, no color will be applied. Only 3-digit and 6-digit hexadecimal
// colors are supported. The leading '#' character is optional.
func BgHexf(hex string, format string, a ...any) string {
	r, g, b := hexToRGB(hex)

	return Bg24Bitf(r, g, b, format, a...)
}
