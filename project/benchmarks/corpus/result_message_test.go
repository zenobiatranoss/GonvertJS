package corpus

import "testing"

func TestResultMessage(t *testing.T) {
	r := Result{Message: "m"}
	if r.Message != "m" {
		t.Fatalf("%#v", r)
	}
}
