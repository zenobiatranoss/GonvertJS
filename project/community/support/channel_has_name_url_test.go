package support

import "testing"

func TestChannelHasNameURL(t *testing.T) {
	if !(Channel{Name: "n", URL: "u"}).HasNameURL() {
		t.Fatal("expected")
	}
}
