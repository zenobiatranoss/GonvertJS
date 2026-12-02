package values

import "testing"

func TestKinds(t *testing.T) {
	if len(Kinds()) < 5 {
		t.Fatal(Kinds())
	}
}
