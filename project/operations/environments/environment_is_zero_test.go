package environments

import "testing"

func TestEnvironmentIsZero(t *testing.T) {
	if !(Environment{}).IsZero() {
		t.Fatal("expected")
	}
}
