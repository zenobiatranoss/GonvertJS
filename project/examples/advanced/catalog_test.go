package advanced

import "testing"

func TestCatalog(t *testing.T) {
	if len(Catalog()) == 0 {
		t.Fatal("expected examples")
	}
}
