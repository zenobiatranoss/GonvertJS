package interop

import "testing"

func TestBindingName(t *testing.T) {
	b := Binding{Name: "n"}
	if b.Name != "n" {
		t.Fatalf("%#v", b)
	}
}
