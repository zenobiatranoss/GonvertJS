package javascript

import "testing"

func TestEmitResult(t *testing.T) {
	r := EmitResult{Code: "c", SourceMap: "m"}
	if r.SourceMap != "m" {
		t.Fatalf("%#v", r)
	}
}
