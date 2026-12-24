package prettyprint

import (
	"fmt"

	"github.com/engmtcdrm/go-ansi/v2"
)

// IntenseBlack formats using the default formats for its operands and returns
// the resulting string with an intense black (gray) foreground. Spaces are
// added between operands when neither is a string.
func IntenseBlack(a ...any) string {
	return wrap(ansi.IntenseBlack, ansi.ResetFg, fmt.Sprint(a...))
}

// IntenseBlackf formats according to a format specifier and returns the
// resulting string with an intense black (gray) foreground.
func IntenseBlackf(format string, a ...any) string {
	return wrap(ansi.IntenseBlack, ansi.ResetFg, fmt.Sprintf(format, a...))
}

// IntenseBlue formats using the default formats for its operands and returns
// the resulting string with an intense blue foreground. Spaces are added
// between operands when neither is a string.
func IntenseBlue(a ...any) string {
	return wrap(ansi.IntenseBlue, ansi.ResetFg, fmt.Sprint(a...))
}

// IntenseBluef formats according to a format specifier and returns the
// resulting string with an intense blue foreground.
func IntenseBluef(format string, a ...any) string {
	return wrap(ansi.IntenseBlue, ansi.ResetFg, fmt.Sprintf(format, a...))
}

// IntenseCyan formats using the default formats for its operands and returns
// the resulting string with an intense cyan foreground. Spaces are added
// between operands when neither is a string.
func IntenseCyan(a ...any) string {
	return wrap(ansi.IntenseCyan, ansi.ResetFg, fmt.Sprint(a...))
}

// IntenseCyanf formats according to a format specifier and returns the
// resulting string with an intense cyan foreground.
func IntenseCyanf(format string, a ...any) string {
	return wrap(ansi.IntenseCyan, ansi.ResetFg, fmt.Sprintf(format, a...))
}

// IntenseGreen formats using the default formats for its operands and returns
// the resulting string with an intense green foreground. Spaces are added
// between operands when neither is a string.
func IntenseGreen(a ...any) string {
	return wrap(ansi.IntenseGreen, ansi.ResetFg, fmt.Sprint(a...))
}

// IntenseGreenf formats according to a format specifier and returns the
// resulting string with an intense green foreground.
func IntenseGreenf(format string, a ...any) string {
	return wrap(ansi.IntenseGreen, ansi.ResetFg, fmt.Sprintf(format, a...))
}

// IntenseMagenta formats using the default formats for its operands and returns
// the resulting string with an intense magenta foreground. Spaces are added
// between operands when neither is a string.
func IntenseMagenta(a ...any) string {
	return wrap(ansi.IntenseMagenta, ansi.ResetFg, fmt.Sprint(a...))
}

// IntenseMagentaf formats according to a format specifier and returns the
// resulting string with an intense magenta foreground.
func IntenseMagentaf(format string, a ...any) string {
	return wrap(ansi.IntenseMagenta, ansi.ResetFg, fmt.Sprintf(format, a...))
}

// IntenseRed formats using the default formats for its operands and returns the
// resulting string with an intense red foreground. Spaces are added between
// operands when neither is a string.
func IntenseRed(a ...any) string {
	return wrap(ansi.IntenseRed, ansi.ResetFg, fmt.Sprint(a...))
}

// IntenseRedf formats according to a format specifier and returns the resulting
// string with an intense red foreground.
func IntenseRedf(format string, a ...any) string {
	return wrap(ansi.IntenseRed, ansi.ResetFg, fmt.Sprintf(format, a...))
}

// IntenseWhite formats using the default formats for its operands and returns
// the resulting string with an intense white foreground. Spaces are added
// between operands when neither is a string.
func IntenseWhite(a ...any) string {
	return wrap(ansi.IntenseWhite, ansi.ResetFg, fmt.Sprint(a...))
}

// IntenseWhitef formats according to a format specifier and returns the
// resulting string with an intense white foreground.
func IntenseWhitef(format string, a ...any) string {
	return wrap(ansi.IntenseWhite, ansi.ResetFg, fmt.Sprintf(format, a...))
}

// IntenseYellow formats using the default formats for its operands and returns
// the resulting string with an intense yellow foreground. Spaces are added
// between operands when neither is a string.
func IntenseYellow(a ...any) string {
	return wrap(ansi.IntenseYellow, ansi.ResetFg, fmt.Sprint(a...))
}

// IntenseYellowf formats according to a format specifier and returns the
// resulting string with an intense yellow foreground.
func IntenseYellowf(format string, a ...any) string {
	return wrap(ansi.IntenseYellow, ansi.ResetFg, fmt.Sprintf(format, a...))
}
