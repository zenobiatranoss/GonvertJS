package packages

import "testing"

func TestIOPackages(t *testing.T) {
	if len(IOPackages()) == 0 {
		t.Fatal("empty")
	}
}
