package prettyprint

import "fmt"

const (
	testInputInt = 123
	testInputStr = "test"
)

// expectedStrAll is the expected formatted string combining [testInputStr] and
// [testInputInt] separated by a space.
var expectedStrAll = fmt.Sprintf("%s %d", testInputStr, testInputInt)
