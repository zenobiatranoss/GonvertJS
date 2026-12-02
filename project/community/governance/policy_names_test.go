package governance

import "testing"

func TestPolicyNames(t *testing.T) {
	if PolicyNames([]Policy{{Name: "p"}})[0] != "p" {
		t.Fatal("bad")
	}
}
