package typechecker

import (
	"go/types"
	"testing"
)

func TestClassifyConversion(t *testing.T) {
	if got := ClassifyConversion(types.Typ[types.Int], types.Typ[types.Int]); got != ConversionIdentity {
		t.Fatalf("got %q", got)
	}
	if got := ClassifyConversion(nil, types.Typ[types.Int]); got != ConversionInvalid {
		t.Fatalf("got %q", got)
	}
}
