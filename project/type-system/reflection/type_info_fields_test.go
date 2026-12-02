package reflection

import "testing"

func TestTypeInfoFields(t *testing.T) {
	ti := TypeInfo{Name: "N", Kind: "struct", PkgPath: "p"}
	if ti.PkgPath != "p" {
		t.Fatalf("%#v", ti)
	}
}
