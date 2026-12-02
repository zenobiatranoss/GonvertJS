package sourcemaps

import "testing"

func TestSourceFields(t *testing.T) {
	s := Source{Path: "p", Content: "c"}
	if s.Content != "c" {
		t.Fatalf("%#v", s)
	}
}
