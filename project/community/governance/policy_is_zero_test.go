package governance

import "testing"

func TestPolicyIsZero(t *testing.T) {
	if !(Policy{}).IsZero() {
		t.Fatal("expected")
	}
}
