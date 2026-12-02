package specs

import "testing"

func TestByStatus(t *testing.T) {
	r := NewRegistry()
	r.Add(Spec{ID: "1", Status: "draft"})
	if len(r.ByStatus("draft")) != 1 {
		t.Fatal("bad")
	}
}
