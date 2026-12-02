package lowering

import "testing"

func TestResultChanged(t *testing.T) {
	r := Result{Changed: false}
	if r.Changed {
		t.Fatalf("%#v", r)
	}
}
