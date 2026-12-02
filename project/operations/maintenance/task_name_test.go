package maintenance

import "testing"

func TestTaskName(t *testing.T) {
	tk := Task{Name: "n"}
	if tk.Name != "n" {
		t.Fatalf("%#v", tk)
	}
}
