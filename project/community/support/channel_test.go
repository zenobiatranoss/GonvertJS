package support

import "testing"

func TestChannel(t *testing.T) {
	c := Channel{Name: "issues", URL: "https://github.com/example", Kind: "github"}
	if c.Kind != "github" {
		t.Fatalf("unexpected: %#v", c)
	}
}
