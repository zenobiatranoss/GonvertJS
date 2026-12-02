package contributions

import "testing"

func TestRequiredLabels(t *testing.T) {
	got := RequiredLabels([]ChecklistItem{{Label: "a", Required: true}, {Label: "b"}})
	if len(got) != 1 || got[0] != "a" {
		t.Fatalf("%#v", got)
	}
}
