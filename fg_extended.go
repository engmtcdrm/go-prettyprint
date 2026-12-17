package prettyprint

import (
	"fmt"

	"github.com/engmtcdrm/go-ansi"
)

// Fg24Bit formats using the default formats for its operands and returns the
// resulting string with an 24-bit foreground color. Spaces are added between
// operands when neither is a string.
//
// r, g, and b must be between 0 and 255 otherwise no color will be applied.
func Fg24Bit(r int, g int, b int, a ...any) string {
	fgColor := ansi.Foreground24Bit(r, g, b)

	if fgColor == "" {
		return fmt.Sprint(a...)
	}

	return fgColor + fmt.Sprint(a...) + ansi.Default
}

// Fg24Bitf formats according to a format specifier and returns the resulting
// string with an 24-bit foreground color.
//
// r, g, and b must be between 0 and 255 otherwise no color will be applied.
func Fg24Bitf(r int, g int, b int, format string, a ...any) string {
	fgColor := ansi.Foreground24Bit(r, g, b)

	if fgColor == "" {
		return fmt.Sprintf(format, a...)
	}

	return fgColor + fmt.Sprintf(format, a...) + ansi.Default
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

	return fgColor + fmt.Sprint(a...) + ansi.Default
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

	return fgColor + fmt.Sprintf(format, a...) + ansi.Default
}
