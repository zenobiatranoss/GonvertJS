package scripts

import "testing"

func TestDescriptions(t *testing.T) {
	if Descriptions([]Script{{Description: "d"}})[0] != "d" {
		t.Fatal("bad")
	}
}
