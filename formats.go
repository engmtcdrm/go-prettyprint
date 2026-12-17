package prettyprint

import (
	"slices"
)

// Format applies the given formatting functions to the message in order and
// returns the resulting string. If no formatting functions are provided, the
// original message is returned.
func Format(msg string, a ...func(...any) string) string {
	if len(a) == 0 {
		return msg
	}

	a2 := slices.Clone(a)

	// Reverse order of formatting functions to apply them in the called order.
	slices.Reverse(a2)

	result := msg
	for _, f := range a2 {
		result = f(result)
	}

	return result
}
