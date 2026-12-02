package environments

import "testing"

func TestPlatforms(t *testing.T) {
	got := Platforms([]Environment{{Platform: "linux"}, {Platform: "linux"}})
	if len(got) != 1 {
		t.Fatal(got)
	}
}
