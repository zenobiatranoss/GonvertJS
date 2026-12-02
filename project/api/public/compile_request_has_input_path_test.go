package public

import "testing"

func TestCompileRequestHasInputPath(t *testing.T) {
	if !(CompileRequest{InputPath: "p"}).HasInputPath() {
		t.Fatal("expected")
	}
}
