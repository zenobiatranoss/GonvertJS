package migration

import "testing"

func TestFromVersions(t *testing.T) {
	got := FromVersions([]Step{{From: "1"}, {From: "1"}, {From: "2"}})
	if len(got) != 2 {
		t.Fatalf("%#v", got)
	}
}
