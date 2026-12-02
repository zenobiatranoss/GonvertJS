package reflection

import "testing"

func TestTypeInfoPkgPath(t *testing.T) {
	ti := TypeInfo{PkgPath: "p"}
	if ti.PkgPath != "p" {
		t.Fatalf("%#v", ti)
	}
}
