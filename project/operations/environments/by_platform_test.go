package environments

import "testing"

func TestByPlatform(t *testing.T) {
	got := ByPlatform([]Environment{{Platform: "linux"}, {Platform: "windows"}}, "linux")
	if len(got) != 1 {
		t.Fatal(got)
	}
}
