// Package prettyprint provides functions for formatting strings with various
// text and background colors, including 8-bit and 24-bit color support.
//
// # Nesting
//
// Styles can be nested, either by passing the result of one style function to
// another or by using [Format]. Each style ends with the narrowest reset
// sequence that applies to it (for example, foreground colors end with the
// default foreground color and bold or dim end with the normal intensity)
// instead of resetting everything. When an inner style closes a style that
// shares its reset sequence, such as [Dim] inside [Bold] or [DoubleUnderline]
// inside [Underline], the outer style is re-applied so the text that follows
// keeps it:
//
//	pp.Bold(pp.Dim("a") + "b") // "b" is still bold
//	pp.Red("a" + pp.Green("b") + "c") // "c" is still red
//
// A full reset sequence (ESC[0m) within the text is followed by the outer
// style being re-applied. Styles applied outside of this package are cleared
// by such a reset.
//
// A leading start sequence or trailing end sequence of the style being applied
// that is already present in the text is not repeated, so
// pp.Red(pp.Red("a")) produces the same output as pp.Red("a").
package prettyprint
