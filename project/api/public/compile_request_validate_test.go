package public

import "testing"

func TestCompileRequestValidate(t *testing.T) {
	if err := (CompileRequest{}).Validate(); err == nil {
		t.Fatal("expected error")
	}
	if err := (CompileRequest{InputPath: "x"}).Validate(); err != nil {
		t.Fatal(err)
	}
}
