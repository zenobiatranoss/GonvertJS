package changelog

import "testing"

func TestCount(t *testing.T) {
	var c Changelog
	c.Add(Entry{})
	if c.Count() != 1 {
		t.Fatal(c.Count())
	}
}
