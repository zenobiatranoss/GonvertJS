package values

import "testing"

func TestZeroBool(t *testing.T) {
	v := ZeroValue(KindBool)
	if v.Kind != KindBool {
		t.Fatalf("%#v", v)
	}
}
