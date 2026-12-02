package reflection

import "testing"

func TestMethodExported(t *testing.T) {
	m := MethodInfo{Exported: true}
	if !m.Exported {
		t.Fatalf("%#v", m)
	}
}
