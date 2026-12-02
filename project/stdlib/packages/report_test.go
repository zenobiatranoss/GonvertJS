package packages

import "testing"

func TestReport(t *testing.T) {
	r := Report{Supported: 1, Partial: 2, Unsupported: 3}
	if r.Supported != 1 {
		t.Fatalf("%#v", r)
	}
}
