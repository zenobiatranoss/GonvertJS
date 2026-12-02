package reflection

import "testing"

func TestTypeInfoHasName(t *testing.T) {
	if !(TypeInfo{Name: "n"}).HasName() {
		t.Fatal("expected")
	}
}
