package prettyprint

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

const (
	testVariable = "variable"
	testValue    = "value"
)

// Tests for [Alert] function.
func Test_Alert(t *testing.T) {
	expected := Yellow(IconAlert) + " " + testInputStr
	result := Alert(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [Alertf] function.
func Test_Alertf(t *testing.T) {
	expected := Yellow(IconAlert) + " " + expectedStrAll
	result := Alertf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [Complete] function.
func Test_Complete(t *testing.T) {
	expected := Green(IconComplete) + " " + testInputStr
	result := Complete(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [Completef] function.
func Test_Completef(t *testing.T) {
	expected := Green(IconComplete) + " " + expectedStrAll
	result := Completef("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [Fail] function.
func Test_Fail(t *testing.T) {
	expected := Red(IconFailed) + " " + testInputStr
	result := Fail(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [Failf] function.
func Test_Failf(t *testing.T) {
	expected := Red(IconFailed) + " " + expectedStrAll
	result := Failf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [Info] function.
func Test_Info(t *testing.T) {
	expected := Cyan(IconInfo) + " " + testInputStr
	result := Info(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [Infof] function.
func Test_Infof(t *testing.T) {
	expected := Cyan(IconInfo) + " " + expectedStrAll
	result := Infof("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [RedAlert] function.
func Test_RedAlert(t *testing.T) {
	expected := Red(IconAlert) + " " + testInputStr
	result := RedAlert(testInputStr)
	assert.Equal(t, expected, result)
}

// Tests for [RedAlertf] function.
func Test_RedAlertf(t *testing.T) {
	expected := Red(IconAlert) + " " + expectedStrAll
	result := RedAlertf("%s %d", testInputStr, testInputInt)
	assert.Equal(t, expected, result)
}

// Tests for [Var] function.
func Test_Var(t *testing.T) {
	expected := fmt.Sprintf("%s %s is set to %s",
		Cyan(IconInfo),
		Cyan(testVariable),
		Green(testValue),
	)
	result := Var(testVariable, testValue)
	assert.Equal(t, expected, result)
}

// Tests for [VarDoubleQuote] function.
func Test_VarDoubleQuote(t *testing.T) {
	expected := fmt.Sprintf("%s \"%s\" is set to \"%s\"",
		Cyan(IconInfo),
		Cyan(testVariable),
		Green(testValue),
	)
	result := VarDoubleQuote(testVariable, testValue)
	assert.Equal(t, expected, result)
}

// Tests for [VarQuote] function.
func Test_VarQuote(t *testing.T) {
	expected := fmt.Sprintf("%s \"%s\" is set to \"%s\"",
		Cyan(IconInfo),
		Cyan(testVariable),
		Green(testValue),
	)
	result := VarQuote(testVariable, testValue)
	assert.Equal(t, expected, result)
}

// Tests for [VarSingleQuote] function.
func Test_VarSingleQuote(t *testing.T) {
	expected := fmt.Sprintf("%s '%s' is set to '%s'",
		Cyan(IconInfo),
		Cyan(testVariable),
		Green(testValue),
	)
	result := VarSingleQuote(testVariable, testValue)
	assert.Equal(t, expected, result)
}
