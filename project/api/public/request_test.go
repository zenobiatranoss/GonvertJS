package public

import "testing"

func TestCompileResult(t *testing.T) {
	r := CompileResult{OutputPath: "out.js", Warnings: []string{"w"}}
	if len(r.Warnings) != 1 {
		t.Fatalf("%#v", r)
	}
}
