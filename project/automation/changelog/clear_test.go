package changelog

import "testing"

func TestChangelogClear(t *testing.T) {
	var c Changelog
	c.Add(Entry{})
	c.Clear()
	if len(c.List()) != 0 {
		t.Fatal("bad")
	}
}
