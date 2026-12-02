package transforms

import "testing"

func TestPassNameString(t *testing.T) {
	if PassAlpha.String() != "alpha" {
		t.Fatal(PassAlpha.String())
	}
}
