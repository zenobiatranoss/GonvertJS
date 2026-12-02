package comparisons

import "testing"

func TestComparisonOutcome(t *testing.T) {
	c := Comparison{Outcome: "o"}
	if c.Outcome != "o" {
		t.Fatalf("%#v", c)
	}
}
