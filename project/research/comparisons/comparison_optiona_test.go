package comparisons

import "testing"

func TestComparisonOptionA(t *testing.T) {
	c := Comparison{OptionA: "a"}
	if c.OptionA != "a" {
		t.Fatalf("%#v", c)
	}
}
