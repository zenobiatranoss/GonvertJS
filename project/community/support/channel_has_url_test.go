package support

import "testing"

func TestChannelHasURL(t *testing.T) {
	if !(Channel{URL: "u"}).HasURL() {
		t.Fatal("expected")
	}
}
