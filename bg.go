package prettyprint

import (
	"fmt"

	"github.com/engmtcdrm/go-ansi"
)

// BlackBg formats using the default formats for its operands and returns the
// resulting string with a black background. Spaces are added between
// operands when neither is a string.
func BlackBg(a ...any) string {
	return wrap(ansi.BlackBg, ansi.DefaultBg, fmt.Sprint(a...))
}

// BlackBgf formats according to a format specifier and returns the resulting
// string with a black background.
func BlackBgf(format string, a ...any) string {
	return wrap(ansi.BlackBg, ansi.DefaultBg, fmt.Sprintf(format, a...))
}

// BlueBg formats using the default formats for its operands and returns the
// resulting string with a blue background. Spaces are added between
// operands when neither is a string.
func BlueBg(a ...any) string {
	return wrap(ansi.BlueBg, ansi.DefaultBg, fmt.Sprint(a...))
}

// BlueBgf formats according to a format specifier and returns the resulting
// string with a blue background.
func BlueBgf(format string, a ...any) string {
	return wrap(ansi.BlueBg, ansi.DefaultBg, fmt.Sprintf(format, a...))
}

// CyanBg formats using the default formats for its operands and returns the
// resulting string with a cyan background. Spaces are added between
// operands when neither is a string.
func CyanBg(a ...any) string {
	return wrap(ansi.CyanBg, ansi.DefaultBg, fmt.Sprint(a...))
}

// CyanBgf formats according to a format specifier and returns the resulting
// string with a cyan background.
func CyanBgf(format string, a ...any) string {
	return wrap(ansi.CyanBg, ansi.DefaultBg, fmt.Sprintf(format, a...))
}

// GreenBg formats using the default formats for its operands and returns the
// resulting string with a green background. Spaces are added between
// operands when neither is a string.
func GreenBg(a ...any) string {
	return wrap(ansi.GreenBg, ansi.DefaultBg, fmt.Sprint(a...))
}

// GreenBgf formats according to a format specifier and returns the resulting
// string with a green background.
func GreenBgf(format string, a ...any) string {
	return wrap(ansi.GreenBg, ansi.DefaultBg, fmt.Sprintf(format, a...))
}

// MagentaBg formats using the default formats for its operands and returns the
// resulting string with a magenta background. Spaces are added between
// operands when neither is a string.
func MagentaBg(a ...any) string {
	return wrap(ansi.MagentaBg, ansi.DefaultBg, fmt.Sprint(a...))
}

// MagentaBgf formats according to a format specifier and returns the resulting
// string with a magenta background.
func MagentaBgf(format string, a ...any) string {
	return wrap(ansi.MagentaBg, ansi.DefaultBg, fmt.Sprintf(format, a...))
}

// RedBg formats using the default formats for its operands and returns the
// resulting string with a red background. Spaces are added between
// operands when neither is a string.
func RedBg(a ...any) string {
	return wrap(ansi.RedBg, ansi.DefaultBg, fmt.Sprint(a...))
}

// RedBgf formats according to a format specifier and returns the resulting
// string with a red background.
func RedBgf(format string, a ...any) string {
	return wrap(ansi.RedBg, ansi.DefaultBg, fmt.Sprintf(format, a...))
}

// WhiteBg formats using the default formats for its operands and returns the
// resulting string with a white background. Spaces are added between
// operands when neither is a string.
func WhiteBg(a ...any) string {
	return wrap(ansi.WhiteBg, ansi.DefaultBg, fmt.Sprint(a...))
}

// WhiteBgf formats according to a format specifier and returns the resulting
// string with a white background.
func WhiteBgf(format string, a ...any) string {
	return wrap(ansi.WhiteBg, ansi.DefaultBg, fmt.Sprintf(format, a...))
}

// YellowBg formats using the default formats for its operands and returns the
// resulting string with a yellow background. Spaces are added between
// operands when neither is a string.
func YellowBg(a ...any) string {
	return wrap(ansi.YellowBg, ansi.DefaultBg, fmt.Sprint(a...))
}

// YellowBgf formats according to a format specifier and returns the resulting
// string with a yellow background.
func YellowBgf(format string, a ...any) string {
	return wrap(ansi.YellowBg, ansi.DefaultBg, fmt.Sprintf(format, a...))
}
