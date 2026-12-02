package comparisons

import "testing"

func TestComparison(t *testing.T) {
	c := Comparison{Subject: "s", OptionA: "a", OptionB: "b", Outcome: "a"}
	if c.Subject == "" {
		t.Fatalf("%#v", c)
	}
}
