package reflection

import "testing"

func TestMethodInfo(t *testing.T) {
	m := MethodInfo{Name: "M", Exported: true}
	if m.Name != "M" {
		t.Fatalf("%#v", m)
	}
}
