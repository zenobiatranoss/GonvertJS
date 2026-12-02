package reflection

import "testing"

func TestTypeInfoHasKind(t *testing.T) {
	if !(TypeInfo{Kind: "k"}).HasKind() {
		t.Fatal("expected")
	}
}
