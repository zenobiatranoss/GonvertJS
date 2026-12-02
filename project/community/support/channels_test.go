package support

import "testing"

func TestChannels(t *testing.T) {
	if Channels([]Channel{{Name: "c"}})[0] != "c" {
		t.Fatal("bad")
	}
}
