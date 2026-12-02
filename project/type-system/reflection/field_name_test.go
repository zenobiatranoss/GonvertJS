package reflection

import "testing"

func TestFieldInfoName(t *testing.T) {
	f := FieldInfo{Name: "F"}
	if f.Name != "F" {
		t.Fatalf("%#v", f)
	}
}
