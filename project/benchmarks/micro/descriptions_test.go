package micro

import "testing"

func TestDescriptions(t *testing.T) {
	if Descriptions([]Case{{Description: "d"}})[0] != "d" {
		t.Fatal("bad")
	}
}
