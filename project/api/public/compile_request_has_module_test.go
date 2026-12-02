package public

import "testing"

func TestCompileRequestHasModule(t *testing.T) {
	if !(CompileRequest{Module: "m"}).HasModule() {
		t.Fatal("expected")
	}
}
