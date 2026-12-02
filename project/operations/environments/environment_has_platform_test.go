package environments

import "testing"

func TestEnvironmentHasPlatform(t *testing.T) {
	if !(Environment{Platform: "linux"}).HasPlatform() {
		t.Fatal("expected")
	}
}
