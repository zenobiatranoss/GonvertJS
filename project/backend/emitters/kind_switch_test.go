package emitters

import "testing"

func TestKindSwitch(t *testing.T) {
	if KindSwitch == "" {
		t.Fatal("empty")
	}
}
