package migration

import "testing"

func TestStepValid(t *testing.T) {
	if !(Step{From: "a", To: "b"}).Valid() {
		t.Fatal("expected")
	}
}
