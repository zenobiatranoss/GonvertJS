package maintenance

import "testing"

func TestDue(t *testing.T) {
	got := Due([]Task{{Schedule: "daily"}, {Schedule: "weekly"}}, "daily")
	if len(got) != 1 {
		t.Fatal(got)
	}
}
