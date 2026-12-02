package guides

import "testing"

func TestGuideHasTitlePath(t *testing.T) {
	if !(Guide{Title: "t", Path: "p"}).HasTitlePath() {
		t.Fatal("expected")
	}
}
