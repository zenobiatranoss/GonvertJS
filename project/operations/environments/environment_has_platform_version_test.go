package environments

import "testing"

func TestEnvironmentHasPlatformVersion(t *testing.T) {
	if !(Environment{Platform: "p", Version: "v"}).HasPlatformVersion() {
		t.Fatal("expected")
	}
}
