package javascript

import "testing"

func TestEmitResultFields(t *testing.T) {
	r := EmitResult{Code: "a", SourceMap: "b"}
	if r.Code != "a" {
		t.Fatalf("%#v", r)
	}
}
