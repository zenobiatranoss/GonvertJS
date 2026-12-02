package javascript

import "testing"

func TestSourceFile(t *testing.T) {
	s := SourceFile{Path: "out.js", Code: "console.log(1)"}
	if s.Path == "" || s.Code == "" {
		t.Fatalf("unexpected: %#v", s)
	}
}
