package packages

import "testing"

func TestCorePackages(t *testing.T) {
	if len(CorePackages()) == 0 {
		t.Fatal("empty")
	}
}
