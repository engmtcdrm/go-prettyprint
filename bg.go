package prettyprint

import (
	"fmt"

	"github.com/engmtcdrm/go-ansi"
)

// BlackBg formats using the default formats for its operands and returns the
// resulting string with a black background. Spaces are added between
// operands when neither is a string.
func BlackBg(a ...any) string {
	return ansi.BlackBg + fmt.Sprint(a...) + ansi.DefaultBg
}

// BlackBgf formats according to a format specifier and returns the resulting
// string with a black background.
func BlackBgf(format string, a ...any) string {
	return ansi.BlackBg + fmt.Sprintf(format, a...) + ansi.DefaultBg
}

// BlueBg formats using the default formats for its operands and returns the
// resulting string with a blue background. Spaces are added between
// operands when neither is a string.
func BlueBg(a ...any) string {
	return ansi.BlueBg + fmt.Sprint(a...) + ansi.DefaultBg
}

// BlueBgf formats according to a format specifier and returns the resulting
// string with a blue background.
func BlueBgf(format string, a ...any) string {
	return ansi.BlueBg + fmt.Sprintf(format, a...) + ansi.DefaultBg
}

// CyanBg formats using the default formats for its operands and returns the
// resulting string with a cyan background. Spaces are added between
// operands when neither is a string.
func CyanBg(a ...any) string {
	return ansi.CyanBg + fmt.Sprint(a...) + ansi.DefaultBg
}

// CyanBgf formats according to a format specifier and returns the resulting
// string with a cyan background.
func CyanBgf(format string, a ...any) string {
	return ansi.CyanBg + fmt.Sprintf(format, a...) + ansi.DefaultBg
}

// GreenBg formats using the default formats for its operands and returns the
// resulting string with a green background. Spaces are added between
// operands when neither is a string.
func GreenBg(a ...any) string {
	return ansi.GreenBg + fmt.Sprint(a...) + ansi.DefaultBg
}

// GreenBgf formats according to a format specifier and returns the resulting
// string with a green background.
func GreenBgf(format string, a ...any) string {
	return ansi.GreenBg + fmt.Sprintf(format, a...) + ansi.DefaultBg
}

// MagentaBg formats using the default formats for its operands and returns the
// resulting string with a magenta background. Spaces are added between
// operands when neither is a string.
func MagentaBg(a ...any) string {
	return ansi.MagentaBg + fmt.Sprint(a...) + ansi.DefaultBg
}

// MagentaBgf formats according to a format specifier and returns the resulting
// string with a magenta background.
func MagentaBgf(format string, a ...any) string {
	return ansi.MagentaBg + fmt.Sprintf(format, a...) + ansi.DefaultBg
}

// RedBg formats using the default formats for its operands and returns the
// resulting string with a red background. Spaces are added between
// operands when neither is a string.
func RedBg(a ...any) string {
	return ansi.RedBg + fmt.Sprint(a...) + ansi.DefaultBg
}

// RedBgf formats according to a format specifier and returns the resulting
// string with a red background.
func RedBgf(format string, a ...any) string {
	return ansi.RedBg + fmt.Sprintf(format, a...) + ansi.DefaultBg
}

// WhiteBg formats using the default formats for its operands and returns the
// resulting string with a white background. Spaces are added between
// operands when neither is a string.
func WhiteBg(a ...any) string {
	return ansi.WhiteBg + fmt.Sprint(a...) + ansi.DefaultBg
}

// WhiteBgf formats according to a format specifier and returns the resulting
// string with a white background.
func WhiteBgf(format string, a ...any) string {
	return ansi.WhiteBg + fmt.Sprintf(format, a...) + ansi.DefaultBg
}

// YellowBg formats using the default formats for its operands and returns the
// resulting string with a yellow background. Spaces are added between
// operands when neither is a string.
func YellowBg(a ...any) string {
	return ansi.YellowBg + fmt.Sprint(a...) + ansi.DefaultBg
}

// YellowBgf formats according to a format specifier and returns the resulting
// string with a yellow background.
func YellowBgf(format string, a ...any) string {
	return ansi.YellowBg + fmt.Sprintf(format, a...) + ansi.DefaultBg
}
