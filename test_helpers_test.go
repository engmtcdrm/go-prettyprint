package prettyprint

import "fmt"

const (
	inputStr = "test"
	inputInt = 123
)

var expectedStrAll = fmt.Sprintf("%s %d", inputStr, inputInt)
