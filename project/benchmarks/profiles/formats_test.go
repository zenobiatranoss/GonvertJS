package profiles

import "testing"

func TestProfileFormats(t *testing.T) {
	if Formats([]Profile{{Format: "json"}})[0] != "json" {
		t.Fatal("bad")
	}
}
