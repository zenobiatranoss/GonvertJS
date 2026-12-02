package artifacts

import "testing"

func TestVersions(t *testing.T) {
	if Versions([]Artifact{{Version: "1"}})[0] != "1" {
		t.Fatal("bad")
	}
}
