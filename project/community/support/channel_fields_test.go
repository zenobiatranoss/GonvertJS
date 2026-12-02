package support

import "testing"

func TestChannelFields(t *testing.T) {
	c := Channel{Name: "n", URL: "u", Kind: "k"}
	if c.Kind != "k" {
		t.Fatalf("%#v", c)
	}
}
