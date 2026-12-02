package proposals

import "testing"

func TestByStatus(t *testing.T) {
	var i Index
	i.Add(Proposal{Status: "draft"})
	if len(i.ByStatus("draft")) != 1 {
		t.Fatal("bad")
	}
}
