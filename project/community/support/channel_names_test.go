package support

import "testing"

func TestChannelNames(t *testing.T) {
	if ChannelNames([]Channel{{Name: "n"}})[0] != "n" {
		t.Fatal("bad")
	}
}
