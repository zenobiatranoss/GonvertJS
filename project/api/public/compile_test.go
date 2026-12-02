package public

import "testing"

func TestCompileRequest(t *testing.T) {
	r := CompileRequest{InputPath: "main.go", OutputPath: "out.js", Module: "commonjs"}
	if r.InputPath != "main.go" || r.Module != "commonjs" {
		t.Fatalf("unexpected: %#v", r)
	}
}
