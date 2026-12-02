package maintenance

import "testing"

func TestTaskOwner(t *testing.T) {
	tk := Task{Owner: "o"}
	if tk.Owner != "o" {
		t.Fatalf("%#v", tk)
	}
}
