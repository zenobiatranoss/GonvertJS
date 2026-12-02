package corpus

import "testing"

func TestResultDuration(t *testing.T) {
	r := Result{DurationMS: 9}
	if r.DurationMS != 9 {
		t.Fatalf("%#v", r)
	}
}
