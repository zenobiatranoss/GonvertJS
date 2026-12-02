package javascript

import "testing"

func TestWriter(t *testing.T) {
	var w Writer
	w.WriteLine("function f() {")
	w.Indent()
	w.WriteLine("return 1;")
	w.Dedent()
	w.WriteLine("}")
	got := w.String()
	want := "function f() {\n\treturn 1;\n}\n"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}
