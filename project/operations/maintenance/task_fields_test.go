package maintenance

import "testing"

func TestTaskFields(t *testing.T) {
	tk := Task{Name: "n", Schedule: "s", Owner: "o"}
	if tk.Owner != "o" {
		t.Fatalf("%#v", tk)
	}
}
