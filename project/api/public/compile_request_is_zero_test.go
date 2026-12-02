package public

import "testing"

func TestCompileRequestIsZero(t *testing.T) {
	if !(CompileRequest{}).IsZero() {
		t.Fatal("expected")
	}
}
