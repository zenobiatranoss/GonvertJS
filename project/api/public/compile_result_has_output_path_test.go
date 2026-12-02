package public

import "testing"

func TestCompileResultHasOutputPath(t *testing.T) {
	if !(CompileResult{OutputPath: "p"}).HasOutputPath() {
		t.Fatal("expected")
	}
}
