package diagrams

import "testing"

func TestCatalogEmpty(t *testing.T) {
	var c Catalog
	if len(c.List()) != 0 {
		t.Fatal("expected empty")
	}
}
