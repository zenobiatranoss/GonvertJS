package sourcemaps

import "testing"

func TestSource(t *testing.T) {
	s := Source{Path: "a.go"}
	if s.Path != "a.go" {
		t.Fatalf("%#v", s)
	}
}
