package migration

import "testing"

func TestStepHasDescription(t *testing.T) {
	if !(Step{Description: "d"}).HasDescription() {
		t.Fatal("expected")
	}
}
