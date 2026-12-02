package comparisons

import "testing"

func TestIndex(t *testing.T) {
	var idx Index
	idx.Add(Comparison{Subject: "emitters", OptionA: "A", OptionB: "B", Outcome: "A"})
	if len(idx.List()) != 1 {
		t.Fatal("expected comparison")
	}
}
