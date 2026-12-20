## Description

The `prettyprint` package provides utilities for formatting strings with ANSI color codes. It includes predefined icons for different message types and functions to format strings with foreground and background colors.

Key Features:

- **Standard Color Formatting**: 8 basic foreground colors (`Black`, `Red`, `Green`, `Yellow`, `Blue`, `Magenta`, `Cyan`, `White`) and background colors (`BlackBg`, `RedBg`, etc.) with both variadic (`Red`) and formatted (`Redf`) versions.
- **Intense/Bright Color Support**: High-intensity variants of all 8 colors for both foreground (`IntenseRed`, `IntenseGreen`, etc.) and background (`IntenseRedBg`, `IntenseGreenBg`, etc.) with formatted versions.
- **8-bit Color Support**: Access to the full 256-color palette with `Fg8Bit`/`Bg8Bit` functions for precise color control (0-255 range), each with formatted versions.
- **24-bit True Color Support**: Full RGB color support with `Fg24Bit`/`Bg24Bit`/`FgHex`/`BgHex` functions allowing any RGB combination (0-255 for each component) or hexadecimal color codes (`#RRGGBB` or `#RGB`), each with formatted versions.
- **Text Formatting**: Style text with `Bold`, `Dim`, `Italic`, `Underline`, `DoubleUnderline`, `Strike`, and `Reverse` formatting, each with formatted versions.
- **Advanced Formatting**: `Format` function to apply multiple formatting functions in sequence.
- **Nesting Support**: Styles can be nested (for example `Bold(Dim("a") + "b")` or `Red("a" + Green("b") + "c")`) and the outer style resumes after an inner style ends. See [Nesting Styles](#nesting-styles).
- **Predefined Message Icons**: Pre-styled icons for common message types (`Complete` ✓, `Alert` !, `Fail` ✗, `Info` i) with automatic color coding.
- **Variable Display Helpers**: Functions like `Var`, `VarSingleQuote`, and `VarDoubleQuote` for displaying variable names and values with consistent formatting.
- **Input Validation**: All color functions validate input ranges and gracefully fall back to plain text for invalid values.

## Installation

prettyprint is available using the standard `go get` command.

Install by running:

```bash
go get github.com/engmtcdrm/go-prettyprint/v2
```

Run tests by running:

```bash
go test github.com/engmtcdrm/go-prettyprint/v2
```

## Usage

Using the alias `pp` makes using the package less verbose.

```go
import pp "github.com/engmtcdrm/go-prettyprint/v2"
```

## Nesting Styles

Styles can be nested, either by passing the result of one style function to another or by using `Format`. Each style ends with the narrowest reset sequence that applies to it (for example, foreground colors end with the default foreground color and bold or dim end with the normal intensity) instead of resetting everything. When an inner style closes a style that shares its reset sequence, such as `Dim` inside `Bold` or `DoubleUnderline` inside `Underline`, the outer style is re-applied so the text that follows keeps it:

```go
pp.Bold(pp.Dim("a") + "b")        // "b" is still bold
pp.Red("a" + pp.Green("b") + "c") // "c" is still red
```

Things to be aware of:

- A full reset sequence (`ESC[0m`) within the text is followed by the outer style being re-applied. Styles applied outside of this package are cleared by such a reset.
- A leading start sequence or trailing end sequence of the style being applied that is already present in the text is not repeated, so `pp.Red(pp.Red("a"))` produces the same output as `pp.Red("a")`.
- Output differs from previous major versions, which ended every style with a full reset (`ESC[0m`).

## Index

- [Variables](<#variables>)
- [func Alert\(msg string\) string](<#Alert>)
- [func Alertf\(msg string, a ...any\) string](<#Alertf>)
- [func Bg24Bit\(r int, g int, b int, a ...any\) string](<#Bg24Bit>)
- [func Bg24Bitf\(r int, g int, b int, format string, a ...any\) string](<#Bg24Bitf>)
- [func Bg8Bit\(color int, a ...any\) string](<#Bg8Bit>)
- [func Bg8Bitf\(color int, format string, a ...any\) string](<#Bg8Bitf>)
- [func BgHex\(hex string, a ...any\) string](<#BgHex>)
- [func BgHexf\(hex string, format string, a ...any\) string](<#BgHexf>)
- [func Black\(a ...any\) string](<#Black>)
- [func BlackBg\(a ...any\) string](<#BlackBg>)
- [func BlackBgf\(format string, a ...any\) string](<#BlackBgf>)
- [func Blackf\(format string, a ...any\) string](<#Blackf>)
- [func Blue\(a ...any\) string](<#Blue>)
- [func BlueBg\(a ...any\) string](<#BlueBg>)
- [func BlueBgf\(format string, a ...any\) string](<#BlueBgf>)
- [func Bluef\(format string, a ...any\) string](<#Bluef>)
- [func Bold\(a ...any\) string](<#Bold>)
- [func Boldf\(format string, a ...any\) string](<#Boldf>)
- [func Complete\(msg string\) string](<#Complete>)
- [func Completef\(msg string, a ...any\) string](<#Completef>)
- [func Cyan\(a ...any\) string](<#Cyan>)
- [func CyanBg\(a ...any\) string](<#CyanBg>)
- [func CyanBgf\(format string, a ...any\) string](<#CyanBgf>)
- [func Cyanf\(format string, a ...any\) string](<#Cyanf>)
- [func Dim\(a ...any\) string](<#Dim>)
- [func Dimf\(format string, a ...any\) string](<#Dimf>)
- [func DoubleUnderline\(a ...any\) string](<#DoubleUnderline>)
- [func DoubleUnderlinef\(format string, a ...any\) string](<#DoubleUnderlinef>)
- [func Fail\(msg string\) string](<#Fail>)
- [func Failf\(msg string, a ...any\) string](<#Failf>)
- [func Fg24Bit\(r int, g int, b int, a ...any\) string](<#Fg24Bit>)
- [func Fg24Bitf\(r int, g int, b int, format string, a ...any\) string](<#Fg24Bitf>)
- [func Fg8Bit\(color int, a ...any\) string](<#Fg8Bit>)
- [func Fg8Bitf\(color int, format string, a ...any\) string](<#Fg8Bitf>)
- [func FgHex\(hex string, a ...any\) string](<#FgHex>)
- [func FgHexf\(hex string, format string, a ...any\) string](<#FgHexf>)
- [func Format\(msg string, styles ...func\(...any\) string\) string](<#Format>)
- [func Green\(a ...any\) string](<#Green>)
- [func GreenBg\(a ...any\) string](<#GreenBg>)
- [func GreenBgf\(format string, a ...any\) string](<#GreenBgf>)
- [func Greenf\(format string, a ...any\) string](<#Greenf>)
- [func Info\(msg string\) string](<#Info>)
- [func Infof\(msg string, a ...any\) string](<#Infof>)
- [func IntenseBlack\(a ...any\) string](<#IntenseBlack>)
- [func IntenseBlackBg\(a ...any\) string](<#IntenseBlackBg>)
- [func IntenseBlackBgf\(format string, a ...any\) string](<#IntenseBlackBgf>)
- [func IntenseBlackf\(format string, a ...any\) string](<#IntenseBlackf>)
- [func IntenseBlue\(a ...any\) string](<#IntenseBlue>)
- [func IntenseBlueBg\(a ...any\) string](<#IntenseBlueBg>)
- [func IntenseBlueBgf\(format string, a ...any\) string](<#IntenseBlueBgf>)
- [func IntenseBluef\(format string, a ...any\) string](<#IntenseBluef>)
- [func IntenseCyan\(a ...any\) string](<#IntenseCyan>)
- [func IntenseCyanBg\(a ...any\) string](<#IntenseCyanBg>)
- [func IntenseCyanBgf\(format string, a ...any\) string](<#IntenseCyanBgf>)
- [func IntenseCyanf\(format string, a ...any\) string](<#IntenseCyanf>)
- [func IntenseGreen\(a ...any\) string](<#IntenseGreen>)
- [func IntenseGreenBg\(a ...any\) string](<#IntenseGreenBg>)
- [func IntenseGreenBgf\(format string, a ...any\) string](<#IntenseGreenBgf>)
- [func IntenseGreenf\(format string, a ...any\) string](<#IntenseGreenf>)
- [func IntenseMagenta\(a ...any\) string](<#IntenseMagenta>)
- [func IntenseMagentaBg\(a ...any\) string](<#IntenseMagentaBg>)
- [func IntenseMagentaBgf\(format string, a ...any\) string](<#IntenseMagentaBgf>)
- [func IntenseMagentaf\(format string, a ...any\) string](<#IntenseMagentaf>)
- [func IntenseRed\(a ...any\) string](<#IntenseRed>)
- [func IntenseRedBg\(a ...any\) string](<#IntenseRedBg>)
- [func IntenseRedBgf\(format string, a ...any\) string](<#IntenseRedBgf>)
- [func IntenseRedf\(format string, a ...any\) string](<#IntenseRedf>)
- [func IntenseWhite\(a ...any\) string](<#IntenseWhite>)
- [func IntenseWhiteBg\(a ...any\) string](<#IntenseWhiteBg>)
- [func IntenseWhiteBgf\(format string, a ...any\) string](<#IntenseWhiteBgf>)
- [func IntenseWhitef\(format string, a ...any\) string](<#IntenseWhitef>)
- [func IntenseYellow\(a ...any\) string](<#IntenseYellow>)
- [func IntenseYellowBg\(a ...any\) string](<#IntenseYellowBg>)
- [func IntenseYellowBgf\(format string, a ...any\) string](<#IntenseYellowBgf>)
- [func IntenseYellowf\(format string, a ...any\) string](<#IntenseYellowf>)
- [func Italic\(a ...any\) string](<#Italic>)
- [func Italicf\(format string, a ...any\) string](<#Italicf>)
- [func Magenta\(a ...any\) string](<#Magenta>)
- [func MagentaBg\(a ...any\) string](<#MagentaBg>)
- [func MagentaBgf\(format string, a ...any\) string](<#MagentaBgf>)
- [func Magentaf\(format string, a ...any\) string](<#Magentaf>)
- [func Red\(a ...any\) string](<#Red>)
- [func RedAlert\(msg string\) string](<#RedAlert>)
- [func RedAlertf\(msg string, a ...any\) string](<#RedAlertf>)
- [func RedBg\(a ...any\) string](<#RedBg>)
- [func RedBgf\(format string, a ...any\) string](<#RedBgf>)
- [func Redf\(format string, a ...any\) string](<#Redf>)
- [func Reverse\(a ...any\) string](<#Reverse>)
- [func Reversef\(format string, a ...any\) string](<#Reversef>)
- [func Strike\(a ...any\) string](<#Strike>)
- [func Strikef\(format string, a ...any\) string](<#Strikef>)
- [func Underline\(a ...any\) string](<#Underline>)
- [func Underlinef\(format string, a ...any\) string](<#Underlinef>)
- [func Var\(variable string, value string\) string](<#Var>)
- [func VarDoubleQuote\(variable string, value string\) string](<#VarDoubleQuote>)
- [func VarSingleQuote\(variable string, value string\) string](<#VarSingleQuote>)
- [func White\(a ...any\) string](<#White>)
- [func WhiteBg\(a ...any\) string](<#WhiteBg>)
- [func WhiteBgf\(format string, a ...any\) string](<#WhiteBgf>)
- [func Whitef\(format string, a ...any\) string](<#Whitef>)
- [func Yellow\(a ...any\) string](<#Yellow>)
- [func YellowBg\(a ...any\) string](<#YellowBg>)
- [func YellowBgf\(format string, a ...any\) string](<#YellowBgf>)
- [func Yellowf\(format string, a ...any\) string](<#Yellowf>)


## Variables

<a name="IconAlert"></a>

```go
var (
    // IconAlert is the icon for an alerted message.
    IconAlert = "[!]"

    // IconComplete is the icon for a completed message.
    IconComplete = "[✓]"

    // IconFailed is the icon for a failed message.
    IconFailed = "[✗]"

    // IconInfo is the icon for an informational message.
    IconInfo = "[i]"
)
```

<a name="Alert"></a>
## func [Alert](<https://github.com/engmtcdrm/go-prettyprint/blob/main/icons.go#L20>)

```go
func Alert(msg string) string
```

Alert returns a string with a yellow exclamation icon and the given message.

<a name="Alertf"></a>
## func [Alertf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/icons.go#L26>)

```go
func Alertf(msg string, a ...any) string
```

Alertf returns a string with a yellow exclamation icon and the given formatted message.

<a name="Bg24Bit"></a>
## func [Bg24Bit](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg_extended.go#L14>)

```go
func Bg24Bit(r int, g int, b int, a ...any) string
```

Bg24Bit formats using the default formats for its operands and returns the resulting string with a 24\-bit background color. Spaces are added between operands when neither is a string.

r, g, and b must be between 0 and 255 otherwise no color will be applied.

<a name="Bg24Bitf"></a>
## func [Bg24Bitf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg_extended.go#L28>)

```go
func Bg24Bitf(r int, g int, b int, format string, a ...any) string
```

Bg24Bitf formats according to a format specifier and returns the resulting string with a 24\-bit background color.

r, g, and b must be between 0 and 255 otherwise no color will be applied.

<a name="Bg8Bit"></a>
## func [Bg8Bit](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg_extended.go#L43>)

```go
func Bg8Bit(color int, a ...any) string
```

Bg8Bit formats using the default formats for its operands and returns the resulting string with an 8\-bit background color. Spaces are added between operands when neither is a string.

color must be between 0 and 255 otherwise no color will be applied.

<a name="Bg8Bitf"></a>
## func [Bg8Bitf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg_extended.go#L57>)

```go
func Bg8Bitf(color int, format string, a ...any) string
```

Bg8Bitf formats according to a format specifier and returns the resulting string with an 8\-bit background color.

color must be between 0 and 255 otherwise no color will be applied.

<a name="BgHex"></a>
## func [BgHex](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg_extended.go#L72>)

```go
func BgHex(hex string, a ...any) string
```

BgHex formats using the default formats for its operands and returns the resulting string with a background color specified by a hex code. Spaces are added between operands when neither is a string. If the hex code is invalid, no color will be applied. Only 3\-digit and 6\-digit hexadecimal colors are supported. The leading '\#' character is optional.

<a name="BgHexf"></a>
## func [BgHexf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg_extended.go#L82>)

```go
func BgHexf(hex string, format string, a ...any) string
```

BgHexf formats according to a format specifier and returns the resulting string with a background color specified by a hex code. If the hex code is invalid, no color will be applied. Only 3\-digit and 6\-digit hexadecimal colors are supported. The leading '\#' character is optional.

<a name="Black"></a>
## func [Black](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg.go#L12>)

```go
func Black(a ...any) string
```

Black formats using the default formats for its operands and returns the resulting string with a black foreground. Spaces are added between operands when neither is a string.

<a name="BlackBg"></a>
## func [BlackBg](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg.go#L12>)

```go
func BlackBg(a ...any) string
```

BlackBg formats using the default formats for its operands and returns the resulting string with a black background. Spaces are added between operands when neither is a string.

<a name="BlackBgf"></a>
## func [BlackBgf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg.go#L18>)

```go
func BlackBgf(format string, a ...any) string
```

BlackBgf formats according to a format specifier and returns the resulting string with a black background.

<a name="Blackf"></a>
## func [Blackf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg.go#L18>)

```go
func Blackf(format string, a ...any) string
```

Blackf formats according to a format specifier and returns the resulting string with a black foreground.

<a name="Blue"></a>
## func [Blue](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg.go#L25>)

```go
func Blue(a ...any) string
```

Blue formats using the default formats for its operands and returns the resulting string with a blue foreground. Spaces are added between operands when neither is a string.

<a name="BlueBg"></a>
## func [BlueBg](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg.go#L25>)

```go
func BlueBg(a ...any) string
```

BlueBg formats using the default formats for its operands and returns the resulting string with a blue background. Spaces are added between operands when neither is a string.

<a name="BlueBgf"></a>
## func [BlueBgf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg.go#L31>)

```go
func BlueBgf(format string, a ...any) string
```

BlueBgf formats according to a format specifier and returns the resulting string with a blue background.

<a name="Bluef"></a>
## func [Bluef](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg.go#L31>)

```go
func Bluef(format string, a ...any) string
```

Bluef formats according to a format specifier and returns the resulting string with a blue foreground.

<a name="Bold"></a>
## func [Bold](<https://github.com/engmtcdrm/go-prettyprint/blob/main/styles.go#L12>)

```go
func Bold(a ...any) string
```

Bold formats using the default formats for its operands and returns the resulting string in bold. Spaces are added between operands when neither is a string.

<a name="Boldf"></a>
## func [Boldf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/styles.go#L18>)

```go
func Boldf(format string, a ...any) string
```

Boldf formats according to a format specifier and returns the resulting string in bold.

<a name="Complete"></a>
## func [Complete](<https://github.com/engmtcdrm/go-prettyprint/blob/main/icons.go#L31>)

```go
func Complete(msg string) string
```

Complete returns a string with a green checkmark icon and the given message.

<a name="Completef"></a>
## func [Completef](<https://github.com/engmtcdrm/go-prettyprint/blob/main/icons.go#L37>)

```go
func Completef(msg string, a ...any) string
```

Completef returns a string with a green checkmark icon and the given formatted message.

<a name="Cyan"></a>
## func [Cyan](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg.go#L38>)

```go
func Cyan(a ...any) string
```

Cyan formats using the default formats for its operands and returns the resulting string with a cyan foreground. Spaces are added between operands when neither is a string.

<a name="CyanBg"></a>
## func [CyanBg](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg.go#L38>)

```go
func CyanBg(a ...any) string
```

CyanBg formats using the default formats for its operands and returns the resulting string with a cyan background. Spaces are added between operands when neither is a string.

<a name="CyanBgf"></a>
## func [CyanBgf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg.go#L44>)

```go
func CyanBgf(format string, a ...any) string
```

CyanBgf formats according to a format specifier and returns the resulting string with a cyan background.

<a name="Cyanf"></a>
## func [Cyanf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg.go#L44>)

```go
func Cyanf(format string, a ...any) string
```

Cyanf formats according to a format specifier and returns the resulting string with a cyan foreground.

<a name="Dim"></a>
## func [Dim](<https://github.com/engmtcdrm/go-prettyprint/blob/main/styles.go#L25>)

```go
func Dim(a ...any) string
```

Dim formats using the default formats for its operands and returns the resulting string in dim. Spaces are added between operands when neither is a string.

<a name="Dimf"></a>
## func [Dimf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/styles.go#L31>)

```go
func Dimf(format string, a ...any) string
```

Dimf formats according to a format specifier and returns the resulting string in dim.

<a name="DoubleUnderline"></a>
## func [DoubleUnderline](<https://github.com/engmtcdrm/go-prettyprint/blob/main/styles.go#L38>)

```go
func DoubleUnderline(a ...any) string
```

DoubleUnderline formats using the default formats for its operands and returns the resulting string with a double underline. Spaces are added between operands when neither is a string.

<a name="DoubleUnderlinef"></a>
## func [DoubleUnderlinef](<https://github.com/engmtcdrm/go-prettyprint/blob/main/styles.go#L44>)

```go
func DoubleUnderlinef(format string, a ...any) string
```

DoubleUnderlinef formats according to a format specifier and returns the resulting string with a double underline.

<a name="Fail"></a>
## func [Fail](<https://github.com/engmtcdrm/go-prettyprint/blob/main/icons.go#L42>)

```go
func Fail(msg string) string
```

Fail returns a string with a red X icon and the given message.

<a name="Failf"></a>
## func [Failf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/icons.go#L47>)

```go
func Failf(msg string, a ...any) string
```

Failf returns a string with a red X icon and the given formatted message.

<a name="Fg24Bit"></a>
## func [Fg24Bit](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg_extended.go#L14>)

```go
func Fg24Bit(r int, g int, b int, a ...any) string
```

Fg24Bit formats using the default formats for its operands and returns the resulting string with an 24\-bit foreground color. Spaces are added between operands when neither is a string.

r, g, and b must be between 0 and 255 otherwise no color will be applied.

<a name="Fg24Bitf"></a>
## func [Fg24Bitf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg_extended.go#L28>)

```go
func Fg24Bitf(r int, g int, b int, format string, a ...any) string
```

Fg24Bitf formats according to a format specifier and returns the resulting string with an 24\-bit foreground color.

r, g, and b must be between 0 and 255 otherwise no color will be applied.

<a name="Fg8Bit"></a>
## func [Fg8Bit](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg_extended.go#L43>)

```go
func Fg8Bit(color int, a ...any) string
```

Fg8Bit formats using the default formats for its operands and returns the resulting string with an 8\-bit foreground color. Spaces are added between operands when neither is a string.

color must be between 0 and 255 otherwise no color will be applied.

<a name="Fg8Bitf"></a>
## func [Fg8Bitf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg_extended.go#L57>)

```go
func Fg8Bitf(color int, format string, a ...any) string
```

Fg8Bitf formats according to a format specifier and returns the resulting string with an 8\-bit foreground color.

color must be between 0 and 255 otherwise no color will be applied.

<a name="FgHex"></a>
## func [FgHex](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg_extended.go#L72>)

```go
func FgHex(hex string, a ...any) string
```

FgHex formats using the default formats for its operands and returns the resulting string with a foreground color specified by a hex code. Spaces are added between operands when neither is a string. If the hex code is invalid, no color will be applied. Only 3\-digit and 6\-digit hexadecimal colors are supported. The leading '\#' character is optional.

<a name="FgHexf"></a>
## func [FgHexf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg_extended.go#L82>)

```go
func FgHexf(hex string, format string, a ...any) string
```

FgHexf formats according to a format specifier and returns the resulting string with a foreground color specified by a hex code. If the hex code is invalid, no color will be applied. Only 3\-digit and 6\-digit hexadecimal colors are supported. The leading '\#' character is optional.

<a name="Format"></a>
## func [Format](<https://github.com/engmtcdrm/go-prettyprint/blob/main/formats.go#L18>)

```go
func Format(msg string, styles ...func(...any) string) string
```

Format applies the formatting functions to the message in reverse order, so the first function is the outermost wrapper. If no formatting functions are provided, the original message is returned.

Styles are nested through the individual style functions, so an outer style resumes after an inner style that shares its reset sequence closes \(for example, [Dim](<#Dim>) inside [Bold](<#Bold>)\). See the package documentation for details on nesting.

<a name="Green"></a>
## func [Green](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg.go#L51>)

```go
func Green(a ...any) string
```

Green formats using the default formats for its operands and returns the resulting string with a green foreground. Spaces are added between operands when neither is a string.

<a name="GreenBg"></a>
## func [GreenBg](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg.go#L51>)

```go
func GreenBg(a ...any) string
```

GreenBg formats using the default formats for its operands and returns the resulting string with a green background. Spaces are added between operands when neither is a string.

<a name="GreenBgf"></a>
## func [GreenBgf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg.go#L57>)

```go
func GreenBgf(format string, a ...any) string
```

GreenBgf formats according to a format specifier and returns the resulting string with a green background.

<a name="Greenf"></a>
## func [Greenf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg.go#L57>)

```go
func Greenf(format string, a ...any) string
```

Greenf formats according to a format specifier and returns the resulting string with a green foreground.

<a name="Info"></a>
## func [Info](<https://github.com/engmtcdrm/go-prettyprint/blob/main/icons.go#L52>)

```go
func Info(msg string) string
```

Info returns a string with a cyan info icon and the given message.

<a name="Infof"></a>
## func [Infof](<https://github.com/engmtcdrm/go-prettyprint/blob/main/icons.go#L57>)

```go
func Infof(msg string, a ...any) string
```

Infof returns a string with a cyan info icon and the given formatted message.

<a name="IntenseBlack"></a>
## func [IntenseBlack](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg_intense.go#L12>)

```go
func IntenseBlack(a ...any) string
```

IntenseBlack formats using the default formats for its operands and returns the resulting string with an intense black \(gray\) foreground. Spaces are added between operands when neither is a string.

<a name="IntenseBlackBg"></a>
## func [IntenseBlackBg](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg_intense.go#L12>)

```go
func IntenseBlackBg(a ...any) string
```

IntenseBlackBg formats using the default formats for its operands and returns the resulting string with an intense black background. Spaces are added between operands when neither is a string.

<a name="IntenseBlackBgf"></a>
## func [IntenseBlackBgf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg_intense.go#L18>)

```go
func IntenseBlackBgf(format string, a ...any) string
```

IntenseBlackBgf formats according to a format specifier and returns the resulting string with an intense black background.

<a name="IntenseBlackf"></a>
## func [IntenseBlackf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg_intense.go#L18>)

```go
func IntenseBlackf(format string, a ...any) string
```

IntenseBlackf formats according to a format specifier and returns the resulting string with an intense black \(gray\) foreground.

<a name="IntenseBlue"></a>
## func [IntenseBlue](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg_intense.go#L25>)

```go
func IntenseBlue(a ...any) string
```

IntenseBlue formats using the default formats for its operands and returns the resulting string with an intense blue foreground. Spaces are added between operands when neither is a string.

<a name="IntenseBlueBg"></a>
## func [IntenseBlueBg](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg_intense.go#L25>)

```go
func IntenseBlueBg(a ...any) string
```

IntenseBlueBg formats using the default formats for its operands and returns the resulting string with an intense blue background. Spaces are added between operands when neither is a string.

<a name="IntenseBlueBgf"></a>
## func [IntenseBlueBgf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg_intense.go#L31>)

```go
func IntenseBlueBgf(format string, a ...any) string
```

IntenseBlueBgf formats according to a format specifier and returns the resulting string with an intense blue background.

<a name="IntenseBluef"></a>
## func [IntenseBluef](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg_intense.go#L31>)

```go
func IntenseBluef(format string, a ...any) string
```

IntenseBluef formats according to a format specifier and returns the resulting string with an intense blue foreground.

<a name="IntenseCyan"></a>
## func [IntenseCyan](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg_intense.go#L38>)

```go
func IntenseCyan(a ...any) string
```

IntenseCyan formats using the default formats for its operands and returns the resulting string with an intense cyan foreground. Spaces are added between operands when neither is a string.

<a name="IntenseCyanBg"></a>
## func [IntenseCyanBg](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg_intense.go#L38>)

```go
func IntenseCyanBg(a ...any) string
```

IntenseCyanBg formats using the default formats for its operands and returns the resulting string with an intense cyan background. Spaces are added between operands when neither is a string.

<a name="IntenseCyanBgf"></a>
## func [IntenseCyanBgf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg_intense.go#L44>)

```go
func IntenseCyanBgf(format string, a ...any) string
```

IntenseCyanBgf formats according to a format specifier and returns the resulting string with an intense cyan background.

<a name="IntenseCyanf"></a>
## func [IntenseCyanf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg_intense.go#L44>)

```go
func IntenseCyanf(format string, a ...any) string
```

IntenseCyanf formats according to a format specifier and returns the resulting string with an intense cyan foreground.

<a name="IntenseGreen"></a>
## func [IntenseGreen](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg_intense.go#L51>)

```go
func IntenseGreen(a ...any) string
```

IntenseGreen formats using the default formats for its operands and returns the resulting string with an intense green foreground. Spaces are added between operands when neither is a string.

<a name="IntenseGreenBg"></a>
## func [IntenseGreenBg](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg_intense.go#L51>)

```go
func IntenseGreenBg(a ...any) string
```

IntenseGreenBg formats using the default formats for its operands and returns the resulting string with an intense green background. Spaces are added between operands when neither is a string.

<a name="IntenseGreenBgf"></a>
## func [IntenseGreenBgf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg_intense.go#L57>)

```go
func IntenseGreenBgf(format string, a ...any) string
```

IntenseGreenBgf formats according to a format specifier and returns the resulting string with an intense green background.

<a name="IntenseGreenf"></a>
## func [IntenseGreenf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg_intense.go#L57>)

```go
func IntenseGreenf(format string, a ...any) string
```

IntenseGreenf formats according to a format specifier and returns the resulting string with an intense green foreground.

<a name="IntenseMagenta"></a>
## func [IntenseMagenta](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg_intense.go#L64>)

```go
func IntenseMagenta(a ...any) string
```

IntenseMagenta formats using the default formats for its operands and returns the resulting string with an intense magenta foreground. Spaces are added between operands when neither is a string.

<a name="IntenseMagentaBg"></a>
## func [IntenseMagentaBg](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg_intense.go#L64>)

```go
func IntenseMagentaBg(a ...any) string
```

IntenseMagentaBg formats using the default formats for its operands and returns the resulting string with an intense magenta background. Spaces are added between operands when neither is a string.

<a name="IntenseMagentaBgf"></a>
## func [IntenseMagentaBgf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg_intense.go#L70>)

```go
func IntenseMagentaBgf(format string, a ...any) string
```

IntenseMagentaBgf formats according to a format specifier and returns the resulting string with an intense magenta background.

<a name="IntenseMagentaf"></a>
## func [IntenseMagentaf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg_intense.go#L70>)

```go
func IntenseMagentaf(format string, a ...any) string
```

IntenseMagentaf formats according to a format specifier and returns the resulting string with an intense magenta foreground.

<a name="IntenseRed"></a>
## func [IntenseRed](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg_intense.go#L77>)

```go
func IntenseRed(a ...any) string
```

IntenseRed formats using the default formats for its operands and returns the resulting string with an intense red foreground. Spaces are added between operands when neither is a string.

<a name="IntenseRedBg"></a>
## func [IntenseRedBg](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg_intense.go#L77>)

```go
func IntenseRedBg(a ...any) string
```

IntenseRedBg formats using the default formats for its operands and returns the resulting string with an intense red background. Spaces are added between operands when neither is a string.

<a name="IntenseRedBgf"></a>
## func [IntenseRedBgf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg_intense.go#L83>)

```go
func IntenseRedBgf(format string, a ...any) string
```

IntenseRedBgf formats according to a format specifier and returns the resulting string with an intense red background.

<a name="IntenseRedf"></a>
## func [IntenseRedf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg_intense.go#L83>)

```go
func IntenseRedf(format string, a ...any) string
```

IntenseRedf formats according to a format specifier and returns the resulting string with an intense red foreground.

<a name="IntenseWhite"></a>
## func [IntenseWhite](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg_intense.go#L90>)

```go
func IntenseWhite(a ...any) string
```

IntenseWhite formats using the default formats for its operands and returns the resulting string with an intense white foreground. Spaces are added between operands when neither is a string.

<a name="IntenseWhiteBg"></a>
## func [IntenseWhiteBg](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg_intense.go#L90>)

```go
func IntenseWhiteBg(a ...any) string
```

IntenseWhiteBg formats using the default formats for its operands and returns the resulting string with an intense white background. Spaces are added between operands when neither is a string.

<a name="IntenseWhiteBgf"></a>
## func [IntenseWhiteBgf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg_intense.go#L96>)

```go
func IntenseWhiteBgf(format string, a ...any) string
```

IntenseWhiteBgf formats according to a format specifier and returns the resulting string with an intense white background.

<a name="IntenseWhitef"></a>
## func [IntenseWhitef](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg_intense.go#L96>)

```go
func IntenseWhitef(format string, a ...any) string
```

IntenseWhitef formats according to a format specifier and returns the resulting string with an intense white foreground.

<a name="IntenseYellow"></a>
## func [IntenseYellow](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg_intense.go#L103>)

```go
func IntenseYellow(a ...any) string
```

IntenseYellow formats using the default formats for its operands and returns the resulting string with an intense yellow foreground. Spaces are added between operands when neither is a string.

<a name="IntenseYellowBg"></a>
## func [IntenseYellowBg](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg_intense.go#L103>)

```go
func IntenseYellowBg(a ...any) string
```

IntenseYellowBg formats using the default formats for its operands and returns the resulting string with an intense yellow background. Spaces are added between operands when neither is a string.

<a name="IntenseYellowBgf"></a>
## func [IntenseYellowBgf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg_intense.go#L109>)

```go
func IntenseYellowBgf(format string, a ...any) string
```

IntenseYellowBgf formats according to a format specifier and returns the resulting string with an intense yellow background.

<a name="IntenseYellowf"></a>
## func [IntenseYellowf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg_intense.go#L109>)

```go
func IntenseYellowf(format string, a ...any) string
```

IntenseYellowf formats according to a format specifier and returns the resulting string with an intense yellow foreground.

<a name="Italic"></a>
## func [Italic](<https://github.com/engmtcdrm/go-prettyprint/blob/main/styles.go#L51>)

```go
func Italic(a ...any) string
```

Italic formats using the default formats for its operands and returns the resulting string in italic. Spaces are added between operands when neither is a string.

<a name="Italicf"></a>
## func [Italicf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/styles.go#L57>)

```go
func Italicf(format string, a ...any) string
```

Italicf formats according to a format specifier and returns the resulting string in italic.

<a name="Magenta"></a>
## func [Magenta](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg.go#L64>)

```go
func Magenta(a ...any) string
```

Magenta formats using the default formats for its operands and returns the resulting string with a magenta foreground. Spaces are added between operands when neither is a string.

<a name="MagentaBg"></a>
## func [MagentaBg](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg.go#L64>)

```go
func MagentaBg(a ...any) string
```

MagentaBg formats using the default formats for its operands and returns the resulting string with a magenta background. Spaces are added between operands when neither is a string.

<a name="MagentaBgf"></a>
## func [MagentaBgf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg.go#L70>)

```go
func MagentaBgf(format string, a ...any) string
```

MagentaBgf formats according to a format specifier and returns the resulting string with a magenta background.

<a name="Magentaf"></a>
## func [Magentaf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg.go#L70>)

```go
func Magentaf(format string, a ...any) string
```

Magentaf formats according to a format specifier and returns the resulting string with a magenta foreground.

<a name="Red"></a>
## func [Red](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg.go#L77>)

```go
func Red(a ...any) string
```

Red formats using the default formats for its operands and returns the resulting string with a red foreground. Spaces are added between operands when neither is a string.

<a name="RedAlert"></a>
## func [RedAlert](<https://github.com/engmtcdrm/go-prettyprint/blob/main/icons.go#L62>)

```go
func RedAlert(msg string) string
```

RedAlert returns a string with a red exclamation icon and the given message.

<a name="RedAlertf"></a>
## func [RedAlertf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/icons.go#L68>)

```go
func RedAlertf(msg string, a ...any) string
```

RedAlertf returns a string with a red exclamation icon and the given formatted message.

<a name="RedBg"></a>
## func [RedBg](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg.go#L77>)

```go
func RedBg(a ...any) string
```

RedBg formats using the default formats for its operands and returns the resulting string with a red background. Spaces are added between operands when neither is a string.

<a name="RedBgf"></a>
## func [RedBgf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg.go#L83>)

```go
func RedBgf(format string, a ...any) string
```

RedBgf formats according to a format specifier and returns the resulting string with a red background.

<a name="Redf"></a>
## func [Redf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg.go#L83>)

```go
func Redf(format string, a ...any) string
```

Redf formats according to a format specifier and returns the resulting string with a red foreground.

<a name="Reverse"></a>
## func [Reverse](<https://github.com/engmtcdrm/go-prettyprint/blob/main/styles.go#L64>)

```go
func Reverse(a ...any) string
```

Reverse formats using the default formats for its operands and returns the resulting string with reversed foreground and background. Spaces are added between operands when neither is a string.

<a name="Reversef"></a>
## func [Reversef](<https://github.com/engmtcdrm/go-prettyprint/blob/main/styles.go#L70>)

```go
func Reversef(format string, a ...any) string
```

Reversef formats according to a format specifier and returns the resulting string with reversed foreground and background.

<a name="Strike"></a>
## func [Strike](<https://github.com/engmtcdrm/go-prettyprint/blob/main/styles.go#L77>)

```go
func Strike(a ...any) string
```

Strike formats using the default formats for its operands and returns the resulting string with a strikethrough. Spaces are added between operands when neither is a string.

<a name="Strikef"></a>
## func [Strikef](<https://github.com/engmtcdrm/go-prettyprint/blob/main/styles.go#L83>)

```go
func Strikef(format string, a ...any) string
```

Strikef formats according to a format specifier and returns the resulting string with a strikethrough.

<a name="Underline"></a>
## func [Underline](<https://github.com/engmtcdrm/go-prettyprint/blob/main/styles.go#L90>)

```go
func Underline(a ...any) string
```

Underline formats using the default formats for its operands and returns the resulting string underlined. Spaces are added between operands when neither is a string.

<a name="Underlinef"></a>
## func [Underlinef](<https://github.com/engmtcdrm/go-prettyprint/blob/main/styles.go#L96>)

```go
func Underlinef(format string, a ...any) string
```

Underlinef formats according to a format specifier and returns the resulting string underlined.

<a name="Var"></a>
## func [Var](<https://github.com/engmtcdrm/go-prettyprint/blob/main/icons.go#L73>)

```go
func Var(variable string, value string) string
```

Var returns a string with the given variable and value.

<a name="VarDoubleQuote"></a>
## func [VarDoubleQuote](<https://github.com/engmtcdrm/go-prettyprint/blob/main/icons.go#L79>)

```go
func VarDoubleQuote(variable string, value string) string
```

VarDoubleQuote returns a string with the given variable and value, double quoted.

<a name="VarSingleQuote"></a>
## func [VarSingleQuote](<https://github.com/engmtcdrm/go-prettyprint/blob/main/icons.go#L85>)

```go
func VarSingleQuote(variable string, value string) string
```

VarSingleQuote returns a string with the given variable and value, single quoted.

<a name="White"></a>
## func [White](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg.go#L90>)

```go
func White(a ...any) string
```

White formats using the default formats for its operands and returns the resulting string with a white foreground. Spaces are added between operands when neither is a string.

<a name="WhiteBg"></a>
## func [WhiteBg](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg.go#L90>)

```go
func WhiteBg(a ...any) string
```

WhiteBg formats using the default formats for its operands and returns the resulting string with a white background. Spaces are added between operands when neither is a string.

<a name="WhiteBgf"></a>
## func [WhiteBgf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg.go#L96>)

```go
func WhiteBgf(format string, a ...any) string
```

WhiteBgf formats according to a format specifier and returns the resulting string with a white background.

<a name="Whitef"></a>
## func [Whitef](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg.go#L96>)

```go
func Whitef(format string, a ...any) string
```

Whitef formats according to a format specifier and returns the resulting string with a white foreground.

<a name="Yellow"></a>
## func [Yellow](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg.go#L103>)

```go
func Yellow(a ...any) string
```

Yellow formats using the default formats for its operands and returns the resulting string with a yellow foreground. Spaces are added between operands when neither is a string.

<a name="YellowBg"></a>
## func [YellowBg](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg.go#L103>)

```go
func YellowBg(a ...any) string
```

YellowBg formats using the default formats for its operands and returns the resulting string with a yellow background. Spaces are added between operands when neither is a string.

<a name="YellowBgf"></a>
## func [YellowBgf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/bg.go#L109>)

```go
func YellowBgf(format string, a ...any) string
```

YellowBgf formats according to a format specifier and returns the resulting string with a yellow background.

<a name="Yellowf"></a>
## func [Yellowf](<https://github.com/engmtcdrm/go-prettyprint/blob/main/fg.go#L109>)

```go
func Yellowf(format string, a ...any) string
```

Yellowf formats according to a format specifier and returns the resulting string with a yellow foreground.

Generated by [gomarkdoc](<https://github.com/princjef/gomarkdoc>)
