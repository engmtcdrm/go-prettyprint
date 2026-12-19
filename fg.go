package prettyprint

import (
	"fmt"

	"github.com/engmtcdrm/go-ansi"
)

// Black formats using the default formats for its operands and returns the
// resulting string with a black foreground. Spaces are added between
// operands when neither is a string.
func Black(a ...any) string {
	return wrap(ansi.Black, ansi.Default, fmt.Sprint(a...))
}

// Blackf formats according to a format specifier and returns the resulting
// string with a black foreground.
func Blackf(format string, a ...any) string {
	return wrap(ansi.Black, ansi.Default, fmt.Sprintf(format, a...))
}

// Blue formats using the default formats for its operands and returns the
// resulting string with a blue foreground. Spaces are added between
// operands when neither is a string.
func Blue(a ...any) string {
	return wrap(ansi.Blue, ansi.Default, fmt.Sprint(a...))
}

// Bluef formats according to a format specifier and returns the resulting
// string with a blue foreground.
func Bluef(format string, a ...any) string {
	return wrap(ansi.Blue, ansi.Default, fmt.Sprintf(format, a...))
}

// Cyan formats using the default formats for its operands and returns the
// resulting string with a cyan foreground. Spaces are added between
// operands when neither is a string.
func Cyan(a ...any) string {
	return wrap(ansi.Cyan, ansi.Default, fmt.Sprint(a...))
}

// Cyanf formats according to a format specifier and returns the resulting
// string with a cyan foreground.
func Cyanf(format string, a ...any) string {
	return wrap(ansi.Cyan, ansi.Default, fmt.Sprintf(format, a...))
}

// Green formats using the default formats for its operands and returns the
// resulting string with a green foreground. Spaces are added between
// operands when neither is a string.
func Green(a ...any) string {
	return wrap(ansi.Green, ansi.Default, fmt.Sprint(a...))
}

// Greenf formats according to a format specifier and returns the resulting
// string with a green foreground.
func Greenf(format string, a ...any) string {
	return wrap(ansi.Green, ansi.Default, fmt.Sprintf(format, a...))
}

// Magenta formats using the default formats for its operands and returns the
// resulting string with a magenta foreground. Spaces are added between
// operands when neither is a string.
func Magenta(a ...any) string {
	return wrap(ansi.Magenta, ansi.Default, fmt.Sprint(a...))
}

// Magentaf formats according to a format specifier and returns the resulting
// string with a magenta foreground.
func Magentaf(format string, a ...any) string {
	return wrap(ansi.Magenta, ansi.Default, fmt.Sprintf(format, a...))
}

// Red formats using the default formats for its operands and returns the
// resulting string with a red foreground. Spaces are added between
// operands when neither is a string.
func Red(a ...any) string {
	return wrap(ansi.Red, ansi.Default, fmt.Sprint(a...))
}

// Redf formats according to a format specifier and returns the resulting
// string with a red foreground.
func Redf(format string, a ...any) string {
	return wrap(ansi.Red, ansi.Default, fmt.Sprintf(format, a...))
}

// White formats using the default formats for its operands and returns the
// resulting string with a white foreground. Spaces are added between
// operands when neither is a string.
func White(a ...any) string {
	return wrap(ansi.White, ansi.Default, fmt.Sprint(a...))
}

// Whitef formats according to a format specifier and returns the resulting
// string with a white foreground.
func Whitef(format string, a ...any) string {
	return wrap(ansi.White, ansi.Default, fmt.Sprintf(format, a...))
}

// Yellow formats using the default formats for its operands and returns the
// resulting string with a yellow foreground. Spaces are added between
// operands when neither is a string.
func Yellow(a ...any) string {
	return wrap(ansi.Yellow, ansi.Default, fmt.Sprint(a...))
}

// Yellowf formats according to a format specifier and returns the resulting
// string with a yellow foreground.
func Yellowf(format string, a ...any) string {
	return wrap(ansi.Yellow, ansi.Default, fmt.Sprintf(format, a...))
}
