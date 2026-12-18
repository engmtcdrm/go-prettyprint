package prettyprint

import "slices"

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
