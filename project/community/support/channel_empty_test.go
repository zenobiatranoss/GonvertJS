package support

import "testing"

func TestChannelEmpty(t *testing.T) {
	c := Channel{}
	if c.Name != "" {
		t.Fatalf("%#v", c)
	}
}
