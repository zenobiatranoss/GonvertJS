package sourcemaps

import "testing"

func TestFileFields(t *testing.T) {
	f := File{Version: 3, File: "out.js"}
	if f.Version != 3 {
		t.Fatalf("%#v", f)
	}
}
