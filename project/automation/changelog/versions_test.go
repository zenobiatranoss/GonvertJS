package changelog

import "testing"

func TestVersions(t *testing.T) {
	var c Changelog
	c.Add(Entry{Version: "1"})
	if c.Versions()[0] != "1" {
		t.Fatal("bad")
	}
}
