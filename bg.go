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

// IntenseBlackBg formats using the default formats for its operands and returns the
// resulting string with a intense black background. Spaces are added between
// operands when neither is a string.
func IntenseBlackBg(a ...any) string {
	return ansi.IntenseBlackBg + fmt.Sprint(a...) + ansi.DefaultBg
}

// IntenseBlackBgf formats according to a format specifier and returns the resulting
// string with a intense black background.
func IntenseBlackBgf(format string, a ...any) string {
	return ansi.IntenseBlackBg + fmt.Sprintf(format, a...) + ansi.DefaultBg
}

// IntenseRedBg formats using the default formats for its operands and returns the
// resulting string with a intense red background. Spaces are added between
// operands when neither is a string.
func IntenseRedBg(a ...any) string {
	return ansi.IntenseRedBg + fmt.Sprint(a...) + ansi.DefaultBg
}

// IntenseRedBgf formats according to a format specifier and returns the resulting
// string with a intense red background.
func IntenseRedBgf(format string, a ...any) string {
	return ansi.IntenseRedBg + fmt.Sprintf(format, a...) + ansi.DefaultBg
}

// IntenseGreenBg formats using the default formats for its operands and returns the
// resulting string with a intense green background. Spaces are added between
// operands when neither is a string.
func IntenseGreenBg(a ...any) string {
	return ansi.IntenseGreenBg + fmt.Sprint(a...) + ansi.DefaultBg
}

// IntenseGreenBgf formats according to a format specifier and returns the resulting
// string with a intense green background.
func IntenseGreenBgf(format string, a ...any) string {
	return ansi.IntenseGreenBg + fmt.Sprintf(format, a...) + ansi.DefaultBg
}

// IntenseYellowBg formats using the default formats for its operands and returns the
// resulting string with a intense yellow background. Spaces are added between
// operands when neither is a string.
func IntenseYellowBg(a ...any) string {
	return ansi.IntenseYellowBg + fmt.Sprint(a...) + ansi.DefaultBg
}

// IntenseYellowBgf formats according to a format specifier and returns the resulting
// string with a intense yellow background.
func IntenseYellowBgf(format string, a ...any) string {
	return ansi.IntenseYellowBg + fmt.Sprintf(format, a...) + ansi.DefaultBg
}

// IntenseBlueBg formats using the default formats for its operands and returns the
// resulting string with a intense blue background. Spaces are added between
// operands when neither is a string.
func IntenseBlueBg(a ...any) string {
	return ansi.IntenseBlueBg + fmt.Sprint(a...) + ansi.DefaultBg
}

// IntenseBlueBgf formats according to a format specifier and returns the resulting
// string with a intense blue background.
func IntenseBlueBgf(format string, a ...any) string {
	return ansi.IntenseBlueBg + fmt.Sprintf(format, a...) + ansi.DefaultBg
}

// IntenseMagentaBg formats using the default formats for its operands and returns the
// resulting string with a intense magenta background. Spaces are added between
// operands when neither is a string.
func IntenseMagentaBg(a ...any) string {
	return ansi.IntenseMagentaBg + fmt.Sprint(a...) + ansi.DefaultBg
}

// IntenseMagentaBgf formats according to a format specifier and returns the resulting
// string with a intense magenta background.
func IntenseMagentaBgf(format string, a ...any) string {
	return ansi.IntenseMagentaBg + fmt.Sprintf(format, a...) + ansi.DefaultBg
}

// IntenseCyanBg formats using the default formats for its operands and returns the
// resulting string with a intense cyan background. Spaces are added between
// operands when neither is a string.
func IntenseCyanBg(a ...any) string {
	return ansi.IntenseCyanBg + fmt.Sprint(a...) + ansi.DefaultBg
}

// IntenseCyanBgf formats according to a format specifier and returns the resulting
// string with a intense cyan background.
func IntenseCyanBgf(format string, a ...any) string {
	return ansi.IntenseCyanBg + fmt.Sprintf(format, a...) + ansi.DefaultBg
}

// IntenseWhiteBg formats using the default formats for its operands and returns the
// resulting string with a intense white background. Spaces are added between
// operands when neither is a string.
func IntenseWhiteBg(a ...any) string {
	return ansi.IntenseWhiteBg + fmt.Sprint(a...) + ansi.DefaultBg
}

// IntenseWhiteBgf formats according to a format specifier and returns the resulting
// string with a intense white background.
func IntenseWhiteBgf(format string, a ...any) string {
	return ansi.IntenseWhiteBg + fmt.Sprintf(format, a...) + ansi.DefaultBg
}

// Bg8Bit formats using the default formats for its operands and returns the
// resulting string with an 8-bit background color. Spaces are added between
// operands when neither is a string.
//
// color must be between 0 and 255 otherwise no color will be applied.
func Bg8Bit(color int, a ...any) string {
	bgColor := ansi.Background8Bit(color)

	if bgColor == "" {
		return fmt.Sprint(a...)
	}

	return bgColor + fmt.Sprint(a...) + ansi.DefaultBg
}

// Bg8Bitf formats according to a format specifier and returns the resulting
// string with an 8-bit background color.
//
// color must be between 0 and 255 otherwise no color will be applied.
func Bg8Bitf(color int, format string, a ...any) string {
	bgColor := ansi.Background8Bit(color)

	if bgColor == "" {
		return fmt.Sprintf(format, a...)
	}

	return bgColor + fmt.Sprintf(format, a...) + ansi.DefaultBg
}

// Bg24Bit formats using the default formats for its operands and returns the
// resulting string with an 24-bit background color. Spaces are added between
// operands when neither is a string.
//
// r, g, and b must be between 0 and 255 otherwise no color will be applied.
func Bg24Bit(r int, g int, b int, a ...any) string {
	bgColor := ansi.Background24Bit(r, g, b)

	if bgColor == "" {
		return fmt.Sprint(a...)
	}

	return bgColor + fmt.Sprint(a...) + ansi.DefaultBg
}

// Bg24Bitf formats according to a format specifier and returns the resulting
// string with an 24-bit background color.
//
// r, g, and b must be between 0 and 255 otherwise no color will be applied.
func Bg24Bitf(r int, g int, b int, format string, a ...any) string {
	bgColor := ansi.Background24Bit(r, g, b)

	if bgColor == "" {
		return fmt.Sprintf(format, a...)
	}

	return bgColor + fmt.Sprintf(format, a...) + ansi.DefaultBg
}
