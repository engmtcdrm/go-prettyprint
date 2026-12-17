package prettyprint

import "fmt"

const (
	testInputInt = 123
	testInputStr = "test"
)

var expectedStrAll = fmt.Sprintf("%s %d", testInputStr, testInputInt)
