package comparisons

import "testing"

func TestComparisonIsZero(t *testing.T) {
	if !(Comparison{}).IsZero() {
		t.Fatal("expected")
	}
}
