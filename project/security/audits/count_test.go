package audits

import "testing"

func TestCount(t *testing.T) {
	if Count([]Audit{{}}) != 1 {
		t.Fatal("bad")
	}
}
