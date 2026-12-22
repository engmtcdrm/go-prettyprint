package prettyprint

import (
	"testing"
)

// Tests for [Bg24Bit] function.
func Test_Bg24Bit(t *testing.T) {
	test24Bit(t, false, Bg24Bit)
}

// Tests for [Bg24Bitf] function.
func Test_Bg24Bitf(t *testing.T) {
	test24Bitf(t, false, Bg24Bitf)
}

// Tests for [Bg8Bit] function.
func Test_Bg8Bit(t *testing.T) {
	test8Bit(t, false, Bg8Bit)
}

// Tests for [Bg8Bitf] function.
func Test_Bg8Bitf(t *testing.T) {
	test8Bitf(t, false, Bg8Bitf)
}

// Tests for [BgHex] function.
func Test_BgHex(t *testing.T) {
	testHex(t, false, BgHex)
}

// Tests for [BgHexf] function.
func Test_BgHexf(t *testing.T) {
	testHexf(t, false, BgHexf)
}
