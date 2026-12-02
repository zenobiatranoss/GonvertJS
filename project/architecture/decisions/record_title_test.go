package decisions

import "testing"

func TestRecordTitle(t *testing.T) {
	r := Record{Title: "t"}
	if r.Title != "t" {
		t.Fatalf("%#v", r)
	}
}
