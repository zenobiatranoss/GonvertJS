package reflection

import "testing"

func TestMethodInfoName(t *testing.T) {
	m := MethodInfo{Name: "M"}
	if m.Name != "M" {
		t.Fatalf("%#v", m)
	}
}
