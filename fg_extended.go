package prettyprint

import (
	"fmt"

	"github.com/engmtcdrm/go-ansi/v2"
)

// Fg24Bit formats using the default formats for its operands and returns the
// resulting string with a 24-bit foreground color. Spaces are added between
// operands when neither is a string.
//
// r, g, and b must be between 0 and 255 otherwise no color will be applied.
func Fg24Bit(r int, g int, b int, a ...any) string {
	fgColor := ansi.Foreground24Bit(r, g, b)

	if fgColor == "" {
		return fmt.Sprint(a...)
	}

	return wrap(fgColor, ansi.ResetFg, fmt.Sprint(a...))
}

// Fg24Bitf formats according to a format specifier and returns the resulting
// string with a 24-bit foreground color.
//
// r, g, and b must be between 0 and 255 otherwise no color will be applied.
func Fg24Bitf(r int, g int, b int, format string, a ...any) string {
	fgColor := ansi.Foreground24Bit(r, g, b)

	if fgColor == "" {
		return fmt.Sprintf(format, a...)
	}

	return wrap(fgColor, ansi.ResetFg, fmt.Sprintf(format, a...))
}

// Fg8Bit formats using the default formats for its operands and returns the
// resulting string with an 8-bit foreground color. Spaces are added between
// operands when neither is a string.
//
// color must be between 0 and 255 otherwise no color will be applied.
func Fg8Bit(color int, a ...any) string {
	fgColor := ansi.Foreground8Bit(color)

	if fgColor == "" {
		return fmt.Sprint(a...)
	}

	return wrap(fgColor, ansi.ResetFg, fmt.Sprint(a...))
}

// Fg8Bitf formats according to a format specifier and returns the resulting
// string with an 8-bit foreground color.
//
// color must be between 0 and 255 otherwise no color will be applied.
func Fg8Bitf(color int, format string, a ...any) string {
	fgColor := ansi.Foreground8Bit(color)

	if fgColor == "" {
		return fmt.Sprintf(format, a...)
	}

	return wrap(fgColor, ansi.ResetFg, fmt.Sprintf(format, a...))
}

// FgHex formats using the default formats for its operands and returns the
// resulting string with a foreground color specified by a hex code. Spaces are
// added between operands when neither is a string. If the hex code is invalid,
// no color will be applied. Only 3-digit and 6-digit hexadecimal colors are
// supported. The leading '#' character is optional.
func FgHex(hex string, a ...any) string {
	r, g, b := hexToRGB(hex)

	return Fg24Bit(r, g, b, a...)
}

// FgHexf formats according to a format specifier and returns the resulting
// string with a foreground color specified by a hex code. If the hex code is
// invalid, no color will be applied. Only 3-digit and 6-digit hexadecimal
// colors are supported. The leading '#' character is optional.
func FgHexf(hex string, format string, a ...any) string {
	r, g, b := hexToRGB(hex)

	return Fg24Bitf(r, g, b, format, a...)
}
