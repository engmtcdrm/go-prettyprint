package prettyprint

import (
	"fmt"

	"github.com/engmtcdrm/go-ansi/v2"
)

// Black formats using the default formats for its operands and returns the
// resulting string with a black foreground. Spaces are added between
// operands when neither is a string.
func Black(a ...any) string {
	return wrap(ansi.Black, ansi.ResetFg, fmt.Sprint(a...))
}

// Blackf formats according to a format specifier and returns the resulting
// string with a black foreground.
func Blackf(format string, a ...any) string {
	return wrap(ansi.Black, ansi.ResetFg, fmt.Sprintf(format, a...))
}

// Blue formats using the default formats for its operands and returns the
// resulting string with a blue foreground. Spaces are added between
// operands when neither is a string.
func Blue(a ...any) string {
	return wrap(ansi.Blue, ansi.ResetFg, fmt.Sprint(a...))
}

// Bluef formats according to a format specifier and returns the resulting
// string with a blue foreground.
func Bluef(format string, a ...any) string {
	return wrap(ansi.Blue, ansi.ResetFg, fmt.Sprintf(format, a...))
}

// Cyan formats using the default formats for its operands and returns the
// resulting string with a cyan foreground. Spaces are added between
// operands when neither is a string.
func Cyan(a ...any) string {
	return wrap(ansi.Cyan, ansi.ResetFg, fmt.Sprint(a...))
}

// Cyanf formats according to a format specifier and returns the resulting
// string with a cyan foreground.
func Cyanf(format string, a ...any) string {
	return wrap(ansi.Cyan, ansi.ResetFg, fmt.Sprintf(format, a...))
}

// Green formats using the default formats for its operands and returns the
// resulting string with a green foreground. Spaces are added between
// operands when neither is a string.
func Green(a ...any) string {
	return wrap(ansi.Green, ansi.ResetFg, fmt.Sprint(a...))
}

// Greenf formats according to a format specifier and returns the resulting
// string with a green foreground.
func Greenf(format string, a ...any) string {
	return wrap(ansi.Green, ansi.ResetFg, fmt.Sprintf(format, a...))
}

// Magenta formats using the default formats for its operands and returns the
// resulting string with a magenta foreground. Spaces are added between
// operands when neither is a string.
func Magenta(a ...any) string {
	return wrap(ansi.Magenta, ansi.ResetFg, fmt.Sprint(a...))
}

// Magentaf formats according to a format specifier and returns the resulting
// string with a magenta foreground.
func Magentaf(format string, a ...any) string {
	return wrap(ansi.Magenta, ansi.ResetFg, fmt.Sprintf(format, a...))
}

// Red formats using the default formats for its operands and returns the
// resulting string with a red foreground. Spaces are added between
// operands when neither is a string.
func Red(a ...any) string {
	return wrap(ansi.Red, ansi.ResetFg, fmt.Sprint(a...))
}

// Redf formats according to a format specifier and returns the resulting
// string with a red foreground.
func Redf(format string, a ...any) string {
	return wrap(ansi.Red, ansi.ResetFg, fmt.Sprintf(format, a...))
}

// White formats using the default formats for its operands and returns the
// resulting string with a white foreground. Spaces are added between
// operands when neither is a string.
func White(a ...any) string {
	return wrap(ansi.White, ansi.ResetFg, fmt.Sprint(a...))
}

// Whitef formats according to a format specifier and returns the resulting
// string with a white foreground.
func Whitef(format string, a ...any) string {
	return wrap(ansi.White, ansi.ResetFg, fmt.Sprintf(format, a...))
}

// Yellow formats using the default formats for its operands and returns the
// resulting string with a yellow foreground. Spaces are added between
// operands when neither is a string.
func Yellow(a ...any) string {
	return wrap(ansi.Yellow, ansi.ResetFg, fmt.Sprint(a...))
}

// Yellowf formats according to a format specifier and returns the resulting
// string with a yellow foreground.
func Yellowf(format string, a ...any) string {
	return wrap(ansi.Yellow, ansi.ResetFg, fmt.Sprintf(format, a...))
}
