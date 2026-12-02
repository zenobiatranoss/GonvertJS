package maintenance

import "testing"

func TestTask(t *testing.T) {
	tk := Task{Name: "clean", Schedule: "daily", Owner: "ops"}
	if tk.Name == "" {
		t.Fatalf("%#v", tk)
	}
}
