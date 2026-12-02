package transforms

import "testing"

func TestPassNameIsAlpha(t *testing.T) {
	if !PassAlpha.IsAlpha() {
		t.Fatal("expected")
	}
}
