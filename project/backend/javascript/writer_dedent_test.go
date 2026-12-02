package javascript

import "testing"

func TestWriterDedentFloor(t *testing.T) {
	var w Writer
	w.Dedent()
	w.WriteLine("x")
	if w.String() != "x\n" {
		t.Fatalf("%q", w.String())
	}
}
