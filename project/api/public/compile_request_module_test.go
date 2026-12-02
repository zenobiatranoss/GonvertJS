package public

import "testing"

func TestCompileRequestModule(t *testing.T) {
	r := CompileRequest{Module: "m"}
	if r.Module != "m" {
		t.Fatalf("%#v", r)
	}
}
