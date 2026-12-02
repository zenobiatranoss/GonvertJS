package javascript

import "testing"

func TestEmitRequest(t *testing.T) {
	r := EmitRequest{PackageName: "main", ModuleName: "main", SourcePath: "main.go"}
	if r.PackageName != "main" {
		t.Fatalf("unexpected: %#v", r)
	}
}
