package reflection

import "testing"

func TestFieldFields(t *testing.T) {
	f := FieldInfo{Name: "n", Type: "t", Tag: "json:\"n\"", Exported: true}
	if !f.Exported {
		t.Fatalf("%#v", f)
	}
}
