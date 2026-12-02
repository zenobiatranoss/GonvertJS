package values

import "testing"

func TestZeroValueKind(t *testing.T) {
	v := ZeroValue(KindObject)
	if v.Kind != KindObject {
		t.Fatalf("%#v", v)
	}
}
