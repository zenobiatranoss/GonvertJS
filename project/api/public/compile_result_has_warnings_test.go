package public

import "testing"

func TestCompileResultHasWarnings(t *testing.T) {
	if !(CompileResult{Warnings: []string{"w"}}).HasWarnings() {
		t.Fatal("expected")
	}
}
