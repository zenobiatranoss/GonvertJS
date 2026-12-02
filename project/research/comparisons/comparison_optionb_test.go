package comparisons

import "testing"

func TestComparisonOptionB(t *testing.T) {
	c := Comparison{OptionB: "b"}
	if c.OptionB != "b" {
		t.Fatalf("%#v", c)
	}
}
