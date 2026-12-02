package coverage

import "testing"

func TestTotalEntries(t *testing.T) {
	if TotalEntries([]interface{}{1}) != 1 {
		t.Fatal("bad")
	}
}
