package reflection

import "testing"

func TestTypeInfo(t *testing.T) {
	ti := TypeInfo{Name: "T", Kind: "struct", PkgPath: "p"}
	if ti.Name != "T" {
		t.Fatalf("unexpected: %#v", ti)
	}
}
