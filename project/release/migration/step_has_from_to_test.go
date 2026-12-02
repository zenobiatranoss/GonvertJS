package migration

import "testing"

func TestStepHasFromTo(t *testing.T) {
	if !(Step{From: "a", To: "b"}).HasFromTo() {
		t.Fatal("expected")
	}
}
