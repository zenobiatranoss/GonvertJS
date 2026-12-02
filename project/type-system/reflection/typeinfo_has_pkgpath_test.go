package reflection

import "testing"

func TestTypeInfoHasPkgPathField(t *testing.T) {
	if !(TypeInfo{PkgPath: "p"}).HasPkgPathField() {
		t.Fatal("expected")
	}
}
