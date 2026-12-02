package reflection

import "testing"

func TestHasPkgPath(t *testing.T) {
	if !(TypeInfo{PkgPath: "p"}).HasPkgPath() {
		t.Fatal("expected")
	}
}
