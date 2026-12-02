package interfaces

import "testing"

func TestMethodSignature(t *testing.T) {
	m := Method{Signature: "s"}
	if m.Signature != "s" {
		t.Fatalf("%#v", m)
	}
}
