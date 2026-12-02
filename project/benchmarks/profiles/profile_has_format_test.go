package profiles

import "testing"

func TestProfileHasFormatField(t *testing.T) {
	if !(Profile{Format: "json"}).HasFormatField() {
		t.Fatal("expected")
	}
}
