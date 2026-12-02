package emitters

import "testing"

func TestCommonKinds(t *testing.T) {
	if len(CommonKinds()) != 4 {
		t.Fatal(CommonKinds())
	}
}
