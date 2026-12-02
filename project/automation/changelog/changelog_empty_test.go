package changelog

import "testing"

func TestChangelogEmpty(t *testing.T) {
	var c Changelog
	if len(c.List()) != 0 {
		t.Fatal("expected empty")
	}
}
