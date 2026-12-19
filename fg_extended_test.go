package prettyprint

import (
	"testing"
)

// Tests for [Fg24Bit] function.
func Test_Fg24Bit(t *testing.T) {
	test24Bit(t, true, Fg24Bit)
}

// Tests for [Fg24Bitf] function.
func Test_Fg24Bitf(t *testing.T) {
	test24Bitf(t, true, Fg24Bitf)
}

// Tests for [Fg8Bit] function.
func Test_Fg8Bit(t *testing.T) {
	test8Bit(t, true, Fg8Bit)
}

// Tests for [Fg8Bitf] function.
func Test_Fg8Bitf(t *testing.T) {
	test8Bitf(t, true, Fg8Bitf)
}
