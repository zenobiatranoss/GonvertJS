package values

import "testing"

func TestValueKind(t *testing.T) {
	v := Value{Kind: KindObject}
	if v.Kind != KindObject {
		t.Fatalf("%#v", v)
	}
}
