package changelog

import "testing"

func TestChangelogLen(t *testing.T) {
	var c Changelog
	c.Add(Entry{})
	if len(c.List()) != 1 {
		t.Fatal("bad")
	}
}
