package policies

import "testing"

func TestPolicyHasNameField(t *testing.T) {
	if !(Policy{Name: "n"}).HasNameField() {
		t.Fatal("expected")
	}
}
