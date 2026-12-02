package diagrams

import "testing"

func TestCatalog(t *testing.T) {
	var c Catalog
	c.Add(Diagram{Name: "d"})
	if len(c.List()) != 1 {
		t.Fatal("expected")
	}
}
