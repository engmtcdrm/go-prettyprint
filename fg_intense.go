package prettyprint

import (
	"fmt"

	"github.com/engmtcdrm/go-ansi"
)

// IntenseBlack formats using the default formats for its operands and returns
// the resulting string with an intense black (gray) foreground. Spaces are
// added between operands when neither is a string.
func IntenseBlack(a ...any) string {
	return ansi.IntenseBlack + fmt.Sprint(a...) + ansi.Default
}

// IntenseBlackf formats according to a format specifier and returns the
// resulting string with an intense black (gray) foreground.
func IntenseBlackf(format string, a ...any) string {
	return ansi.IntenseBlack + fmt.Sprintf(format, a...) + ansi.Default
}

// IntenseBlue formats using the default formats for its operands and returns
// the resulting string with an intense blue foreground. Spaces are added
// between operands when neither is a string.
func IntenseBlue(a ...any) string {
	return ansi.IntenseBlue + fmt.Sprint(a...) + ansi.Default
}

// IntenseBluef formats according to a format specifier and returns the
// resulting string with an intense blue foreground.
func IntenseBluef(format string, a ...any) string {
	return ansi.IntenseBlue + fmt.Sprintf(format, a...) + ansi.Default
}

// IntenseCyan formats using the default formats for its operands and returns
// the resulting string with an intense cyan foreground. Spaces are added
// between operands when neither is a string.
func IntenseCyan(a ...any) string {
	return ansi.IntenseCyan + fmt.Sprint(a...) + ansi.Default
}

// IntenseCyanf formats according to a format specifier and returns the
// resulting string with an intense cyan foreground.
func IntenseCyanf(format string, a ...any) string {
	return ansi.IntenseCyan + fmt.Sprintf(format, a...) + ansi.Default
}

// IntenseGreen formats using the default formats for its operands and returns
// the resulting string with an intense green foreground. Spaces are added
// between operands when neither is a string.
func IntenseGreen(a ...any) string {
	return ansi.IntenseGreen + fmt.Sprint(a...) + ansi.Default
}

// IntenseGreenf formats according to a format specifier and returns the
// resulting string with an intense green foreground.
func IntenseGreenf(format string, a ...any) string {
	return ansi.IntenseGreen + fmt.Sprintf(format, a...) + ansi.Default
}

// IntenseMagenta formats using the default formats for its operands and returns
// the resulting string with an intense magenta foreground. Spaces are added
// between operands when neither is a string.
func IntenseMagenta(a ...any) string {
	return ansi.IntenseMagenta + fmt.Sprint(a...) + ansi.Default
}

// IntenseMagentaf formats according to a format specifier and returns the
// resulting string with an intense magenta foreground.
func IntenseMagentaf(format string, a ...any) string {
	return ansi.IntenseMagenta + fmt.Sprintf(format, a...) + ansi.Default
}

// IntenseRed formats using the default formats for its operands and returns the
// resulting string with an intense red foreground. Spaces are added between
// operands when neither is a string.
func IntenseRed(a ...any) string {
	return ansi.IntenseRed + fmt.Sprint(a...) + ansi.Default
}

// IntenseRedf formats according to a format specifier and returns the resulting
// string with an intense red foreground.
func IntenseRedf(format string, a ...any) string {
	return ansi.IntenseRed + fmt.Sprintf(format, a...) + ansi.Default
}

// IntenseWhite formats using the default formats for its operands and returns
// the resulting string with an intense white foreground. Spaces are added
// between operands when neither is a string.
func IntenseWhite(a ...any) string {
	return ansi.IntenseWhite + fmt.Sprint(a...) + ansi.Default
}

// IntenseWhitef formats according to a format specifier and returns the
// resulting string with an intense white foreground.
func IntenseWhitef(format string, a ...any) string {
	return ansi.IntenseWhite + fmt.Sprintf(format, a...) + ansi.Default
}

// IntenseYellow formats using the default formats for its operands and returns
// the resulting string with an intense yellow foreground. Spaces are added
// between operands when neither is a string.
func IntenseYellow(a ...any) string {
	return ansi.IntenseYellow + fmt.Sprint(a...) + ansi.Default
}

// IntenseYellowf formats according to a format specifier and returns the
// resulting string with an intense yellow foreground.
func IntenseYellowf(format string, a ...any) string {
	return ansi.IntenseYellow + fmt.Sprintf(format, a...) + ansi.Default
}
