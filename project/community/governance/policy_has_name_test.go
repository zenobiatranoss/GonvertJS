package governance

import "testing"

func TestPolicyHasName(t *testing.T) {
	if !(Policy{Name: "n"}).HasName() {
		t.Fatal("expected")
	}
}
