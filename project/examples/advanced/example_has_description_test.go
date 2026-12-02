package advanced

import "testing"

func TestExampleHasDescription(t *testing.T) {
	if !(Example{Description: "d"}).HasDescription() {
		t.Fatal("expected")
	}
}
