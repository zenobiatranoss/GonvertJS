package tutorials

import "testing"

func TestTutorialHasLevel(t *testing.T) {
	if !(Tutorial{Level: "beginner"}).HasLevel() {
		t.Fatal("expected")
	}
}
