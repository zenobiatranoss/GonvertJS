package environments

import "testing"

func TestEnvironmentHasName(t *testing.T) {
	if !(Environment{Name: "n"}).HasName() {
		t.Fatal("expected")
	}
}
