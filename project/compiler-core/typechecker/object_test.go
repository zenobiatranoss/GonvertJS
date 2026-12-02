package typechecker

import "testing"

func TestObjectInfo(t *testing.T) {
	o := ObjectInfo{Name: "x", Exported: true}
	if !o.Exported {
		t.Fatalf("%#v", o)
	}
}
