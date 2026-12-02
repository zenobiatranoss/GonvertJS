package public

import "testing"

func TestCompileResultIsZero(t *testing.T) {
	if !(CompileResult{}).IsZero() {
		t.Fatal("expected")
	}
}
