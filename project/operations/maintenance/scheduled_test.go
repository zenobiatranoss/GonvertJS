package maintenance

import "testing"

func TestScheduled(t *testing.T) {
	got := Scheduled([]Task{{Schedule: "daily"}, {}})
	if len(got) != 1 {
		t.Fatal(got)
	}
}
