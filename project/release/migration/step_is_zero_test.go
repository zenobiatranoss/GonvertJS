package migration

import "testing"

func TestStepIsZero(t *testing.T) {
	if !(Step{}).IsZero() {
		t.Fatal("expected")
	}
}
