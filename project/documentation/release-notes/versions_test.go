package releasenotes

import "testing"

func TestVersions(t *testing.T) {
	if Versions([]Note{{Version: "v"}})[0] != "v" {
		t.Fatal("bad")
	}
}
