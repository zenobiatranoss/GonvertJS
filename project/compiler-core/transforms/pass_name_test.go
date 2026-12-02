package transforms

import "testing"

func TestPassName(t *testing.T) {
	if PassAlpha == "" || PassBeta == "" {
		t.Fatal("empty")
	}
}
