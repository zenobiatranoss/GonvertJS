package reflection

import "testing"

func TestTypeInfoIsZero(t *testing.T) {
	if !(TypeInfo{}).IsZero() {
		t.Fatal("expected")
	}
}
