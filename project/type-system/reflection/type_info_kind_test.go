package reflection

import "testing"

func TestTypeInfoKind(t *testing.T) {
	ti := TypeInfo{Kind: "struct"}
	if ti.Kind != "struct" {
		t.Fatalf("%#v", ti)
	}
}
