package guides

import "testing"

func TestGuideHasTitle(t *testing.T) {
	if !(Guide{Title: "T"}).HasTitle() {
		t.Fatal("expected")
	}
}
