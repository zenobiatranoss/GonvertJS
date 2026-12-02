package governance

import "testing"

func TestPolicyCount(t *testing.T) {
	if PolicyCount([]Policy{{}}) != 1 {
		t.Fatal("bad")
	}
}
