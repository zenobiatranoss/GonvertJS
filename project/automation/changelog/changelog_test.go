package changelog

import "testing"

func TestChangelog(t *testing.T) {
	var c Changelog
	c.Add(Entry{Version: "1.0.0", Summary: "initial"})
	if len(c.List()) != 1 {
		t.Fatal("expected entry")
	}
}
