package comparisons

import "testing"

func TestComparisonHasSubject(t *testing.T) {
	if !(Comparison{Subject: "s"}).HasSubject() {
		t.Fatal("expected")
	}
}
