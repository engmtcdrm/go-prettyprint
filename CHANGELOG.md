# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [v2.0.1] - 2026-12-24

### Fixed

- fix: downgraded Go version to support older versions ([#14](https://github.com/engmtcdrm/go-prettyprint/pull/14))

### Changed

- build: upgraded ansi package to v2 ([#13](https://github.com/engmtcdrm/go-prettyprint/pull/13))
- chore: updated upgrade-packages to also upgrade test only packages ([#13](https://github.com/engmtcdrm/go-prettyprint/pull/13))

## [v2.0.0] - 2026-12-21

### Added

- feat: added functions for using hex codes to color foreground and background ([#10](https://github.com/engmtcdrm/go-prettyprint/pull/10))

### Changed

- build: upgraded Go to 1.27.5 and Go packages ([#4](https://github.com/engmtcdrm/go-prettyprint/pull/4))
- **Breaking:** the module path is now `github.com/engmtcdrm/go-prettyprint/v2`; update imports accordingly ([#7](https://github.com/engmtcdrm/go-prettyprint/pull/7))
- **Breaking:** refactor: styles now end with targeted ANSI reset sequences (for example `ESC[39m`, `ESC[49m`, `ESC[22m`) instead of a full reset (`ESC[0m`), so output bytes differ from v1. Anything matching `\x1b[0m`, such as golden tests or log parsers, must be updated ([#9](https://github.com/engmtcdrm/go-prettyprint/pull/9))
- Nested styles now keep the outer style after an inner style ends, for example `Bold(Dim("a") + "b")` and `Red("a" + Green("b") + "c")` ([#9](https://github.com/engmtcdrm/go-prettyprint/pull/9))
- **Breaking:** `Format` now treats the first style as the outermost wrapper (it was the innermost). With conflicting styles, such as `Format(s, Red, Green)`, the last style now wins where the first used to ([#9](https://github.com/engmtcdrm/go-prettyprint/pull/9))

### Removed

- **Breaking:** refactor: remove deprecated functions ([#8](https://github.com/engmtcdrm/go-prettyprint/pull/8))

## [v1.2.2] - 2026-07-15

### Changed

- build: Upgrade Go to 1.26.5
- build: Upgrade Go packages

## [v1.2.1] - 2026-06-05

### Changed

- build: Upgraded Go to 1.26.4

## [v1.2.0] - 2025-09-04

### Added

#### Intense/Bright Color Support

- Added `IntenseBlack` and `IntenseBlackf` for intense black (gray) foreground
- Added `IntenseRed` and `IntenseRedf` for intense red foreground
- Added `IntenseGreen` and `IntenseGreenf` for intense green foreground
- Added `IntenseYellow` and `IntenseYellowf` for intense yellow foreground
- Added `IntenseBlue` and `IntenseBluef` for intense blue foreground
- Added `IntenseMagenta` and `IntenseMagentaf` for intense magenta foreground
- Added `IntenseCyan` and `IntenseCyanf` for intense cyan foreground
- Added `IntenseWhite` and `IntenseWhitef` for intense white foreground
- Added `IntenseBlackBg` and `IntenseBlackBgf` for intense black background
- Added `IntenseRedBg` and `IntenseRedBgf` for intense red background
- Added `IntenseGreenBg` and `IntenseGreenBgf` for intense green background
- Added `IntenseYellowBg` and `IntenseYellowBgf` for intense yellow background
- Added `IntenseBlueBg` and `IntenseBlueBgf` for intense blue background
- Added `IntenseMagentaBg` and `IntenseMagentaBgf` for intense magenta background
- Added `IntenseCyanBg` and `IntenseCyanBgf` for intense cyan background
- Added `IntenseWhiteBg` and `IntenseWhiteBgf` for intense white background

#### 8-bit and 24-bit Color Support

- Added `Fg8Bit` and `Fg8Bitf` for 8-bit foreground colors (0-255 range)
- Added `Bg8Bit` and `Bg8Bitf` for 8-bit background colors (0-255 range)
- Added `Fg24Bit` and `Fg24Bitf` for 24-bit RGB foreground colors
- Added `Bg24Bit` and `Bg24Bitf` for 24-bit RGB background colors

#### Text Formatting Functions

- Added `Bold` and `Boldf` for bold text formatting
- Added `Dim` and `Dimf` for dim/faint text formatting
- Added `Italic` and `Italicf` for italic text formatting
- Added `Underline` and `Underlinef` for underlined text formatting
- Added `DoubleUnderline` and `DoubleUnderlinef` for double underlined text formatting
- Added `Strike` and `Strikef` for strikethrough text formatting
- Added `Reverse` and `Reversef` for reversed foreground/background colors
- Added `Format` function to apply multiple formatting functions in sequence

#### Icon and Message Functions

- Added `Completef` for formatted completion messages with green checkmark
- Added `Alertf` for formatted alert messages with yellow exclamation
- Added `RedAlertf` for formatted red alert messages with red exclamation
- Added `Failf` for formatted failure messages with red X
- Added `Infof` for formatted info messages with cyan info icon
- Added `VarSingleQuote` for displaying variables with single quotes
- Added `VarDoubleQuote` for displaying variables with double quotes

### Deprecated

- Marked `VarQuote` as deprecated in favor of `VarDoubleQuote` for clarity

## [v1.1.0] - 2025-01-03

### Added

- Added funcs `BlackBg` and `BlackBgf`
- Added funcs `RedBg` and `RedBgf`
- Added funcs `GreenBg` and `GreenBgf`
- Added funcs `YellowBg` and `YellowBgf`
- Added funcs `BlueBg` and `BlueBgf`
- Added funcs `MagentaBg` and `MagentaBgf`
- Added funcs `CyanBg` and `CyanBgf`
- Added funcs `WhiteBg` and `WhiteBgf`

## [v1.0.0] - 2024-12-30

Initial release testing versioning in go. This version is identical to v0.1.0 and was removed.

## [v0.1.0] - 2024-12-30

Initial release
