package profiles

import "testing"

func TestByFormat(t *testing.T) {
	got := ByFormat([]Profile{{Format: "json"}}, "json")
	if len(got) != 1 {
		t.Fatal(got)
	}
}
