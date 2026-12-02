package basics

import "testing"

func TestCatalogNonEmpty(t *testing.T) {
	for _, e := range Catalog() {
		if e.Name == "" {
			t.Fatalf("%#v", e)
		}
	}
}
