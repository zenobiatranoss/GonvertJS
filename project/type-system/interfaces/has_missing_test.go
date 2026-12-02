package interfaces

import "testing"

func TestHasMissing(t *testing.T) {
	r := SatisfactionResult{Missing: []string{"M"}}
	if !r.HasMissing() {
		t.Fatal("expected")
	}
}
