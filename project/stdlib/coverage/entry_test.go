package coverage

import "testing"

func TestEntry(t *testing.T) {
	e := Entry{Package: "fmt", Covered: 1, Total: 2}
	if e.Total != 2 {
		t.Fatalf("%#v", e)
	}
}
