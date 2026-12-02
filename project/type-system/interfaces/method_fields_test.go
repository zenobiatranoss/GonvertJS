package interfaces

import "testing"

func TestMethodFields(t *testing.T) {
	m := Method{Name: "N", Signature: "func()"}
	if m.Name != "N" {
		t.Fatalf("%#v", m)
	}
}
