package support

import "testing"

func TestChannelURL(t *testing.T) {
	c := Channel{URL: "u"}
	if c.URL != "u" {
		t.Fatalf("%#v", c)
	}
}
