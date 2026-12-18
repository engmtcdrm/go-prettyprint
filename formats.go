package prettyprint

import (
	"slices"
	"strings"
)

// Format applies the formatting functions to the message in reverse order,
// so the first function is the outermost wrapper. If no formatting functions
// are provided, the original message is returned.
func Format(msg string, styles ...func(...any) string) string {
	if len(styles) == 0 {
		return msg
	}

	result := msg
	for _, style := range slices.Backward(styles) {
		result = style(result)
	}

	return result
}

// wrap surrounds the string s with start and end, and ensures that any
// occurrences of end within s are properly escaped by inserting start before
// them.
func wrap(start, end, s string) string {
	return start + strings.ReplaceAll(s, end, end+start) + end
}
