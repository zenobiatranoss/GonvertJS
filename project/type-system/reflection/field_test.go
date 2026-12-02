package reflection

import "testing"

func TestFieldInfo(t *testing.T) {
	f := FieldInfo{Name: "X", Type: "int", Exported: true}
	if !f.Exported || f.Name != "X" {
		t.Fatalf("unexpected: %#v", f)
	}
}
