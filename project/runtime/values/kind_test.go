package values

import "testing"

func TestZeroValue(t *testing.T) {
	v := ZeroValue(KindString)
	if v.Kind != KindString {
		t.Fatalf("got %q", v.Kind)
	}
}
