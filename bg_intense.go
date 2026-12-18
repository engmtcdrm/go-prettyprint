package prettyprint

import (
	"fmt"

	"github.com/engmtcdrm/go-ansi"
)

// IntenseBlackBg formats using the default formats for its operands and returns
// the resulting string with an intense black background. Spaces are added
// between operands when neither is a string.
func IntenseBlackBg(a ...any) string {
	return wrap(ansi.IntenseBlackBg, ansi.DefaultBg, fmt.Sprint(a...))
}

// IntenseBlackBgf formats according to a format specifier and returns the
// resulting string with an intense black background.
func IntenseBlackBgf(format string, a ...any) string {
	return wrap(ansi.IntenseBlackBg, ansi.DefaultBg, fmt.Sprintf(format, a...))
}

// IntenseBlueBg formats using the default formats for its operands and returns
// the resulting string with an intense blue background. Spaces are added
// between operands when neither is a string.
func IntenseBlueBg(a ...any) string {
	return wrap(ansi.IntenseBlueBg, ansi.DefaultBg, fmt.Sprint(a...))
}

// IntenseBlueBgf formats according to a format specifier and returns the
// resulting string with an intense blue background.
func IntenseBlueBgf(format string, a ...any) string {
	return wrap(ansi.IntenseBlueBg, ansi.DefaultBg, fmt.Sprintf(format, a...))
}

// IntenseCyanBg formats using the default formats for its operands and returns
// the resulting string with an intense cyan background. Spaces are added
// between operands when neither is a string.
func IntenseCyanBg(a ...any) string {
	return wrap(ansi.IntenseCyanBg, ansi.DefaultBg, fmt.Sprint(a...))
}

// IntenseCyanBgf formats according to a format specifier and returns the
// resulting string with an intense cyan background.
func IntenseCyanBgf(format string, a ...any) string {
	return wrap(ansi.IntenseCyanBg, ansi.DefaultBg, fmt.Sprintf(format, a...))
}

// IntenseGreenBg formats using the default formats for its operands and returns
// the resulting string with an intense green background. Spaces are added
// between operands when neither is a string.
func IntenseGreenBg(a ...any) string {
	return wrap(ansi.IntenseGreenBg, ansi.DefaultBg, fmt.Sprint(a...))
}

// IntenseGreenBgf formats according to a format specifier and returns the
// resulting string with an intense green background.
func IntenseGreenBgf(format string, a ...any) string {
	return wrap(ansi.IntenseGreenBg, ansi.DefaultBg, fmt.Sprintf(format, a...))
}

// IntenseMagentaBg formats using the default formats for its operands and
// returns the resulting string with an intense magenta background. Spaces are
// added between operands when neither is a string.
func IntenseMagentaBg(a ...any) string {
	return wrap(ansi.IntenseMagentaBg, ansi.DefaultBg, fmt.Sprint(a...))
}

// IntenseMagentaBgf formats according to a format specifier and returns the
// resulting string with an intense magenta background.
func IntenseMagentaBgf(format string, a ...any) string {
	return wrap(ansi.IntenseMagentaBg, ansi.DefaultBg, fmt.Sprintf(format, a...))
}

// IntenseRedBg formats using the default formats for its operands and returns
// the resulting string with an intense red background. Spaces are added between
// operands when neither is a string.
func IntenseRedBg(a ...any) string {
	return wrap(ansi.IntenseRedBg, ansi.DefaultBg, fmt.Sprint(a...))
}

// IntenseRedBgf formats according to a format specifier and returns the
// resulting string with an intense red background.
func IntenseRedBgf(format string, a ...any) string {
	return wrap(ansi.IntenseRedBg, ansi.DefaultBg, fmt.Sprintf(format, a...))
}

// IntenseWhiteBg formats using the default formats for its operands and returns
// the resulting string with an intense white background. Spaces are added
// between operands when neither is a string.
func IntenseWhiteBg(a ...any) string {
	return wrap(ansi.IntenseWhiteBg, ansi.DefaultBg, fmt.Sprint(a...))
}

// IntenseWhiteBgf formats according to a format specifier and returns the
// resulting string with an intense white background.
func IntenseWhiteBgf(format string, a ...any) string {
	return wrap(ansi.IntenseWhiteBg, ansi.DefaultBg, fmt.Sprintf(format, a...))
}

// IntenseYellowBg formats using the default formats for its operands and
// returns the resulting string with an intense yellow background. Spaces are
// added between operands when neither is a string.
func IntenseYellowBg(a ...any) string {
	return wrap(ansi.IntenseYellowBg, ansi.DefaultBg, fmt.Sprint(a...))
}

// IntenseYellowBgf formats according to a format specifier and returns the
// resulting string with an intense yellow background.
func IntenseYellowBgf(format string, a ...any) string {
	return wrap(ansi.IntenseYellowBg, ansi.DefaultBg, fmt.Sprintf(format, a...))
}
