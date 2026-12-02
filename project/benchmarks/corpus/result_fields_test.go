package corpus

import "testing"

func TestResultFields(t *testing.T) {
	r := Result{Name: "n", Passed: true, DurationMS: 5, Message: "m"}
	if r.Message != "m" {
		t.Fatalf("%#v", r)
	}
}
