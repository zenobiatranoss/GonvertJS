package public

import "testing"

func TestCompileResultWarningCount(t *testing.T) {
	r := CompileResult{Warnings: []string{"w"}}
	if r.WarningCount() != 1 {
		t.Fatal(r.WarningCount())
	}
}
