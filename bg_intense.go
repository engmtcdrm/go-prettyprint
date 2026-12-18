package prettyprint

import (
	"fmt"

	"github.com/engmtcdrm/go-ansi"
)

// IntenseBlackBg formats using the default formats for its operands and returns
// the resulting string with an intense black background. Spaces are added
// between operands when neither is a string.
func IntenseBlackBg(a ...any) string {
	return ansi.IntenseBlackBg + fmt.Sprint(a...) + ansi.DefaultBg
}

// IntenseBlackBgf formats according to a format specifier and returns the
// resulting string with an intense black background.
func IntenseBlackBgf(format string, a ...any) string {
	return ansi.IntenseBlackBg + fmt.Sprintf(format, a...) + ansi.DefaultBg
}

// IntenseBlueBg formats using the default formats for its operands and returns
// the resulting string with an intense blue background. Spaces are added
// between operands when neither is a string.
func IntenseBlueBg(a ...any) string {
	return ansi.IntenseBlueBg + fmt.Sprint(a...) + ansi.DefaultBg
}

// IntenseBlueBgf formats according to a format specifier and returns the
// resulting string with an intense blue background.
func IntenseBlueBgf(format string, a ...any) string {
	return ansi.IntenseBlueBg + fmt.Sprintf(format, a...) + ansi.DefaultBg
}

// IntenseCyanBg formats using the default formats for its operands and returns
// the resulting string with an intense cyan background. Spaces are added
// between operands when neither is a string.
func IntenseCyanBg(a ...any) string {
	return ansi.IntenseCyanBg + fmt.Sprint(a...) + ansi.DefaultBg
}

// IntenseCyanBgf formats according to a format specifier and returns the
// resulting string with an intense cyan background.
func IntenseCyanBgf(format string, a ...any) string {
	return ansi.IntenseCyanBg + fmt.Sprintf(format, a...) + ansi.DefaultBg
}

// IntenseGreenBg formats using the default formats for its operands and returns
// the resulting string with an intense green background. Spaces are added
// between operands when neither is a string.
func IntenseGreenBg(a ...any) string {
	return ansi.IntenseGreenBg + fmt.Sprint(a...) + ansi.DefaultBg
}

// IntenseGreenBgf formats according to a format specifier and returns the
// resulting string with an intense green background.
func IntenseGreenBgf(format string, a ...any) string {
	return ansi.IntenseGreenBg + fmt.Sprintf(format, a...) + ansi.DefaultBg
}

// IntenseMagentaBg formats using the default formats for its operands and
// returns the resulting string with an intense magenta background. Spaces are
// added between operands when neither is a string.
func IntenseMagentaBg(a ...any) string {
	return ansi.IntenseMagentaBg + fmt.Sprint(a...) + ansi.DefaultBg
}

// IntenseMagentaBgf formats according to a format specifier and returns the
// resulting string with an intense magenta background.
func IntenseMagentaBgf(format string, a ...any) string {
	return ansi.IntenseMagentaBg + fmt.Sprintf(format, a...) + ansi.DefaultBg
}

// IntenseRedBg formats using the default formats for its operands and returns
// the resulting string with an intense red background. Spaces are added between
// operands when neither is a string.
func IntenseRedBg(a ...any) string {
	return ansi.IntenseRedBg + fmt.Sprint(a...) + ansi.DefaultBg
}

// IntenseRedBgf formats according to a format specifier and returns the
// resulting string with an intense red background.
func IntenseRedBgf(format string, a ...any) string {
	return ansi.IntenseRedBg + fmt.Sprintf(format, a...) + ansi.DefaultBg
}

// IntenseWhiteBg formats using the default formats for its operands and returns
// the resulting string with an intense white background. Spaces are added
// between operands when neither is a string.
func IntenseWhiteBg(a ...any) string {
	return ansi.IntenseWhiteBg + fmt.Sprint(a...) + ansi.DefaultBg
}

// IntenseWhiteBgf formats according to a format specifier and returns the
// resulting string with an intense white background.
func IntenseWhiteBgf(format string, a ...any) string {
	return ansi.IntenseWhiteBg + fmt.Sprintf(format, a...) + ansi.DefaultBg
}

// IntenseYellowBg formats using the default formats for its operands and
// returns the resulting string with an intense yellow background. Spaces are
// added between operands when neither is a string.
func IntenseYellowBg(a ...any) string {
	return ansi.IntenseYellowBg + fmt.Sprint(a...) + ansi.DefaultBg
}

// IntenseYellowBgf formats according to a format specifier and returns the
// resulting string with an intense yellow background.
func IntenseYellowBgf(format string, a ...any) string {
	return ansi.IntenseYellowBg + fmt.Sprintf(format, a...) + ansi.DefaultBg
}
