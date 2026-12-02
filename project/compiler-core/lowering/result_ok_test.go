package lowering

import "testing"

func TestResultOK(t *testing.T) {
	r := Result{}
	if !r.OK() {
		t.Fatal("expected")
	}
}
