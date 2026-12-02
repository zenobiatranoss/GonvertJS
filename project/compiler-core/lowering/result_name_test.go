package lowering

import "testing"

func TestResultName(t *testing.T) {
	r := Result{PassName: "p"}
	if r.PassName != "p" {
		t.Fatalf("%#v", r)
	}
}
