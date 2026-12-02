package decisions

import "testing"

func TestIndex(t *testing.T) {
	var idx Index
	idx.Add(Record{ID: "ADR-001", Title: "Test", Status: StatusAccepted})
	items := idx.List()
	if len(items) != 1 || items[0].ID != "ADR-001" {
		t.Fatalf("unexpected: %#v", items)
	}
}
