package governance

import "testing"

func TestPolicyHasDescription(t *testing.T) {
	if !(Policy{Description: "d"}).HasDescription() {
		t.Fatal("expected")
	}
}
