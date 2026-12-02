package support

import "testing"

func TestRequestChannels(t *testing.T) {
	got := RequestChannels([]Request{{Channel: "a"}, {Channel: "a"}})
	if len(got) != 1 {
		t.Fatal(got)
	}
}
