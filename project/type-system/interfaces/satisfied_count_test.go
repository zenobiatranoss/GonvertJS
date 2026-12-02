package interfaces

import "testing"

func TestMissingCount(t *testing.T) {
	r := SatisfactionResult{Missing: []string{"M"}}
	if r.MissingCount() != 1 {
		t.Fatal(r.MissingCount())
	}
}
