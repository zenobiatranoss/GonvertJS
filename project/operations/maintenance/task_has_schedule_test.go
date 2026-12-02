package maintenance

import "testing"

func TestTaskHasSchedule(t *testing.T) {
	if !(Task{Schedule: "daily"}).HasSchedule() {
		t.Fatal("expected")
	}
}
