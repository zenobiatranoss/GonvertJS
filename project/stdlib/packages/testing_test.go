package packages

import "testing"

func TestTestingPackages(t *testing.T) {
	if len(TestingPackages()) == 0 {
		t.Fatal("empty")
	}
}
