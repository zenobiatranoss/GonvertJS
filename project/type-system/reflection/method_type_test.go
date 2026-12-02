package reflection

import "testing"

func TestMethodType(t *testing.T) {
	m := MethodInfo{Type: "t"}
	if m.Type != "t" {
		t.Fatalf("%#v", m)
	}
}
