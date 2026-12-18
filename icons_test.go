package prettyprint_test

import (
	"testing"

	"github.com/engmtcdrm/go-prettyprint/v2"
	"github.com/stretchr/testify/assert"
)

// Tests for [prettyprint.Complete] function.
func TestComplete(t *testing.T) {
	expected := "\x1b[32m[✓]\x1b[0m test"
	result := prettyprint.Complete("test")
	assert.Equal(t, expected, result)
}

// Tests for [prettyprint.Alert] function.
func TestAlert(t *testing.T) {
	expected := "\x1b[33m[!]\x1b[0m test"
	result := prettyprint.Alert("test")
	assert.Equal(t, expected, result)
}

// Tests for [prettyprint.RedAlert] function.
func TestRedAlert(t *testing.T) {
	expected := "\x1b[31m[!]\x1b[0m test"
	result := prettyprint.RedAlert("test")
	assert.Equal(t, expected, result)
}

// Tests for [prettyprint.Fail] function.
func TestFail(t *testing.T) {
	expected := "\x1b[31m[✗]\x1b[0m test"
	result := prettyprint.Fail("test")
	assert.Equal(t, expected, result)
}

// Tests for [prettyprint.Info] function.
func TestInfo(t *testing.T) {
	expected := "\x1b[36m[i]\x1b[0m test"
	result := prettyprint.Info("test")
	assert.Equal(t, expected, result)
}

// Tests for [prettyprint.Var] function.
func TestVar(t *testing.T) {
	expected := "\x1b[36m[i]\x1b[0m \x1b[36mvariable\x1b[0m is set to \x1b[32mvalue\x1b[0m"
	result := prettyprint.Var("variable", "value")
	assert.Equal(t, expected, result)
}

// Tests for [prettyprint.VarDoubleQuote] function.
func TestVarQuote(t *testing.T) {
	expected := "\x1b[36m[i]\x1b[0m \"\x1b[36mvariable\x1b[0m\" is set to \"\x1b[32mvalue\x1b[0m\""
	result := prettyprint.VarDoubleQuote("variable", "value")
	assert.Equal(t, expected, result)
}

// Tests for [prettyprint.Completef] function.
func TestCompletef(t *testing.T) {
	expected := "\x1b[32m[✓]\x1b[0m test 123"
	result := prettyprint.Completef("test %d", 123)
	assert.Equal(t, expected, result)
}

// Tests for [prettyprint.Alertf] function.
func TestAlertf(t *testing.T) {
	expected := "\x1b[33m[!]\x1b[0m test 123"
	result := prettyprint.Alertf("test %d", 123)
	assert.Equal(t, expected, result)
}

// Tests for [prettyprint.RedAlertf] function.
func TestRedAlertf(t *testing.T) {
	expected := "\x1b[31m[!]\x1b[0m test 123"
	result := prettyprint.RedAlertf("test %d", 123)
	assert.Equal(t, expected, result)
}

// Tests for [prettyprint.Failf] function.
func TestFailf(t *testing.T) {
	expected := "\x1b[31m[✗]\x1b[0m test 123"
	result := prettyprint.Failf("test %d", 123)
	assert.Equal(t, expected, result)
}

// Tests for [prettyprint.Infof] function.
func TestInfof(t *testing.T) {
	expected := "\x1b[36m[i]\x1b[0m test 123"
	result := prettyprint.Infof("test %d", 123)
	assert.Equal(t, expected, result)
}

// Tests for [prettyprint.VarSingleQuote] function.
func TestVarSingleQuote(t *testing.T) {
	expected := "\x1b[36m[i]\x1b[0m '\x1b[36mvariable\x1b[0m' is set to '\x1b[32mvalue\x1b[0m'"
	result := prettyprint.VarSingleQuote("variable", "value")
	assert.Equal(t, expected, result)
}

// Tests for [prettyprint.VarQuote] function.
func TestVarQuoteDeprecated(t *testing.T) {
	expected := "\x1b[36m[i]\x1b[0m \"\x1b[36mvariable\x1b[0m\" is set to \"\x1b[32mvalue\x1b[0m\""
	result := prettyprint.VarQuote("variable", "value")
	assert.Equal(t, expected, result)
}
