package web

import "testing"

func TestCatalog(t *testing.T) {
	if len(Catalog()) == 0 {
		t.Fatal("empty")
	}
}
