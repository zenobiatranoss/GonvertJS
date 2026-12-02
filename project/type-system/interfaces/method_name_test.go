package interfaces

import "testing"

func TestMethodName(t *testing.T) {
	m := Method{Name: "M"}
	if m.Name != "M" {
		t.Fatalf("%#v", m)
	}
}
