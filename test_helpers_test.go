package prettyprint

import "fmt"

const (
	inputInt = 123
	inputStr = "test"
)

var expectedStrAll = fmt.Sprintf("%s %d", inputStr, inputInt)
