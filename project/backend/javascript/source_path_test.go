package javascript

import "testing"

func TestSourceFilePath(t *testing.T) {
	s := SourceFile{Path: "p"}
	if s.Path != "p" {
		t.Fatalf("%#v", s)
	}
}
