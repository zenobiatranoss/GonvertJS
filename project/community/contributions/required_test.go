package contributions

import "testing"

func TestRequired(t *testing.T) {
	got := Required([]ChecklistItem{{Required: true}, {Required: false}})
	if len(got) != 1 {
		t.Fatal(got)
	}
}
