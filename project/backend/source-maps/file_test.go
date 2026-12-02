package sourcemaps

import "testing"

func TestFile(t *testing.T) {
	f := File{Version: 3, File: "out.js", Sources: []string{"a.go"}, Mappings: "AAAA"}
	if f.Version != 3 || f.File != "out.js" {
		t.Fatalf("unexpected: %#v", f)
	}
}
