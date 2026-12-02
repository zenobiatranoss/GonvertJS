package transforms

import "testing"

func TestPassNameIsBeta(t *testing.T) {
	if !PassBeta.IsBeta() {
		t.Fatal("expected")
	}
}
