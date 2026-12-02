package typechecker

import "testing"

func TestConversionKinds(t *testing.T) {
	for _, k := range []ConversionKind{ConversionIdentity, ConversionNumeric, ConversionString, ConversionPointer, ConversionUnsafe, ConversionInvalid} {
		if k == "" {
			t.Fatal("empty")
		}
	}
}
