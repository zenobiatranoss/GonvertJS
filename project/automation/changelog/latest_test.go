package changelog

import "testing"

func TestChangelogLatest(t *testing.T) {
	var c Changelog
	c.Add(Entry{Version: "1"})
	e, ok := c.Latest()
	if !ok || e.Version != "1" {
		t.Fatalf("%#v %v", e, ok)
	}
}
