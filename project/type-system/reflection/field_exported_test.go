package reflection

import "testing"

func TestFieldExported(t *testing.T) {
	f := FieldInfo{Exported: true}
	if !f.Exported {
		t.Fatalf("%#v", f)
	}
}
