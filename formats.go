package prettyprint

import (
	"slices"
)

// Format applies the formatting functions to the message in reverse order,
// so the first function is the outermost wrapper. If no formatting functions
// are provided, the original message is returned.
func Format(msg string, styles ...func(...any) string) string {
	if len(styles) == 0 {
		return msg
	}

	a2 := slices.Clone(styles)

	// Reverse the order to apply the innermost formatting function first.
	slices.Reverse(a2)

	result := msg
	for _, f := range a2 {
		result = f(result)
	}

	return result
}
