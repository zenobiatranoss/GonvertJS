package changelog

import "testing"

func TestHasVersion(t *testing.T) {
	var c Changelog
	c.Add(Entry{Version: "1"})
	if !c.HasVersion("1") {
		t.Fatal("expected")
	}
}
