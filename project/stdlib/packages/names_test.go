package packages

import "testing"

func TestNames(t *testing.T) {
	got := Names([]PackageStatus{{Name: "a"}, {Name: "b"}})
	if len(got) != 2 || got[1] != "b" {
		t.Fatalf("%#v", got)
	}
}
