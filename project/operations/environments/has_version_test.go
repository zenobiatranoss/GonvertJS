package environments

import "testing"

func TestEnvironmentHasVersion(t *testing.T) {
	if !(Environment{Version: "1"}).HasVersion() {
		t.Fatal("expected")
	}
}
