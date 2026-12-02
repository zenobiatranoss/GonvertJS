package javascript

import "testing"

func TestSourceFileMap(t *testing.T) {
	s := SourceFile{Map: "m"}
	if s.Map != "m" {
		t.Fatalf("%#v", s)
	}
}
