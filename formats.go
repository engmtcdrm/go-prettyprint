package prettyprint

import (
	"slices"
	"strings"

	"github.com/engmtcdrm/go-ansi"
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
// occurrences of end or [ansi.Reset] within s are properly escaped by inserting
// start before them.
func wrap(start, end, s string) string {
	// Trim the leading/trailing start and end sequences from the string to
	// avoid double wrapping
	replaced := strings.TrimPrefix(s, start)
	replaced = strings.TrimSuffix(replaced, end)

	// Add start after end to ensure proper wrapping
	replaced = strings.ReplaceAll(replaced, end, end+start)

	// Add start after [ansi.Reset] to ensure proper wrapping, unless it was
	// already handled as end
	if end != ansi.Reset {
		replaced = strings.ReplaceAll(replaced, ansi.Reset, ansi.Reset+start)
	}

	return start + replaced + end
}
