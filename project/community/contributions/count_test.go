package contributions

import "testing"

func TestCount(t *testing.T) {
	if Count([]ChecklistItem{{}}) != 1 {
		t.Fatal("bad")
	}
}
