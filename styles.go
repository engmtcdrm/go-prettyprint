package prettyprint

import (
	"fmt"

	"github.com/engmtcdrm/go-ansi/v2"
)

// Bold formats using the default formats for its operands and returns the
// resulting string in bold. Spaces are added between operands when neither is a
// string.
func Bold(a ...any) string {
	return wrap(ansi.Bold, ansi.ResetIntensity, fmt.Sprint(a...))
}

// Boldf formats according to a format specifier and returns the resulting
// string in bold.
func Boldf(format string, a ...any) string {
	return wrap(ansi.Bold, ansi.ResetIntensity, fmt.Sprintf(format, a...))
}

// Dim formats using the default formats for its operands and returns the
// resulting string in dim. Spaces are added between operands when neither is a
// string.
func Dim(a ...any) string {
	return wrap(ansi.Dim, ansi.ResetIntensity, fmt.Sprint(a...))
}

// Dimf formats according to a format specifier and returns the resulting
// string in dim.
func Dimf(format string, a ...any) string {
	return wrap(ansi.Dim, ansi.ResetIntensity, fmt.Sprintf(format, a...))
}

// DoubleUnderline formats using the default formats for its operands and
// returns the resulting string with a double underline. Spaces are added
// between operands when neither is a string.
func DoubleUnderline(a ...any) string {
	return wrap(ansi.DoubleUnderline, ansi.ResetUnderline, fmt.Sprint(a...))
}

// DoubleUnderlinef formats according to a format specifier and returns the
// resulting string with a double underline.
func DoubleUnderlinef(format string, a ...any) string {
	return wrap(ansi.DoubleUnderline, ansi.ResetUnderline, fmt.Sprintf(format, a...))
}

// Italic formats using the default formats for its operands and returns the
// resulting string in italic. Spaces are added between operands when neither is
// a string.
func Italic(a ...any) string {
	return wrap(ansi.Italic, ansi.ResetItalic, fmt.Sprint(a...))
}

// Italicf formats according to a format specifier and returns the resulting
// string in italic.
func Italicf(format string, a ...any) string {
	return wrap(ansi.Italic, ansi.ResetItalic, fmt.Sprintf(format, a...))
}

// Reverse formats using the default formats for its operands and returns the
// resulting string with reversed foreground and background. Spaces are added
// between operands when neither is a string.
func Reverse(a ...any) string {
	return wrap(ansi.Reverse, ansi.ResetReverse, fmt.Sprint(a...))
}

// Reversef formats according to a format specifier and returns the resulting
// string with reversed foreground and background.
func Reversef(format string, a ...any) string {
	return wrap(ansi.Reverse, ansi.ResetReverse, fmt.Sprintf(format, a...))
}

// Strike formats using the default formats for its operands and returns the
// resulting string with a strikethrough. Spaces are added between
// operands when neither is a string.
func Strike(a ...any) string {
	return wrap(ansi.Strike, ansi.ResetStrike, fmt.Sprint(a...))
}

// Strikef formats according to a format specifier and returns the resulting
// string with a strikethrough.
func Strikef(format string, a ...any) string {
	return wrap(ansi.Strike, ansi.ResetStrike, fmt.Sprintf(format, a...))
}

// Underline formats using the default formats for its operands and returns the
// resulting string underlined. Spaces are added between operands when neither
// is a string.
func Underline(a ...any) string {
	return wrap(ansi.Underline, ansi.ResetUnderline, fmt.Sprint(a...))
}

// Underlinef formats according to a format specifier and returns the resulting
// string underlined.
func Underlinef(format string, a ...any) string {
	return wrap(ansi.Underline, ansi.ResetUnderline, fmt.Sprintf(format, a...))
}
