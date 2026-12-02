package lowering

import "testing"

func TestResult(t *testing.T) {
	r := Result{PassName: "normalize", Changed: true}
	if !r.Changed || r.PassName == "" {
		t.Fatalf("unexpected: %#v", r)
	}
}
