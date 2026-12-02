package public

import "testing"

func TestCompileResultPath(t *testing.T) {
	r := CompileResult{OutputPath: "p"}
	if r.OutputPath != "p" {
		t.Fatalf("%#v", r)
	}
}
