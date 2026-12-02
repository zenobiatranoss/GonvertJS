package comparisons

import "testing"

func TestComparisonSubject(t *testing.T) {
	c := Comparison{Subject: "s"}
	if c.Subject != "s" {
		t.Fatalf("%#v", c)
	}
}
