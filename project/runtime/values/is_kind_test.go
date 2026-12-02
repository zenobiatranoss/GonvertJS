package values

import "testing"

func TestIsKind(t *testing.T) {
	v := Value{Kind: KindBool}
	if !v.IsKind(KindBool) {
		t.Fatal("expected")
	}
}
