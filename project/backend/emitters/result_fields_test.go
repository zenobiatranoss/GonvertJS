package emitters

import "testing"

func TestResultFields(t *testing.T) {
	r := Result{Code: "c", Consumed: false}
	if r.Consumed {
		t.Fatalf("%#v", r)
	}
}
