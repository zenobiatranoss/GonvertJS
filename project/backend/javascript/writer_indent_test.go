package javascript

import "testing"

func TestWriterIndent(t *testing.T) {
	var w Writer
	w.Indent()
	w.WriteLine("x")
	if w.String() != "\tx\n" {
		t.Fatalf("%q", w.String())
	}
}
