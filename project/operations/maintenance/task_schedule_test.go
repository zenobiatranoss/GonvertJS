package maintenance

import "testing"

func TestTaskSchedule(t *testing.T) {
	tk := Task{Schedule: "daily"}
	if tk.Schedule != "daily" {
		t.Fatalf("%#v", tk)
	}
}
