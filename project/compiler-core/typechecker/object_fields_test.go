package typechecker

import "testing"

func TestObjectInfoFields(t *testing.T) {
	o := ObjectInfo{Name: "n", Package: "p", Exported: true}
	if o.Package != "p" {
		t.Fatalf("%#v", o)
	}
}
