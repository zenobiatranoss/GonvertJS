package migration

import "testing"

func TestStepHasTo(t *testing.T) {
	if !(Step{To: "2"}).HasTo() {
		t.Fatal("expected")
	}
}
