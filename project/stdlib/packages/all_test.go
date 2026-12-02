package packages

import "testing"

func TestAllCategoryPackages(t *testing.T) {
	if len(AllCategoryPackages()) == 0 {
		t.Fatal("empty")
	}
}
