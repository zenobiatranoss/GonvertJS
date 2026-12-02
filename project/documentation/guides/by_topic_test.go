package guides

import "testing"

func TestByTopic(t *testing.T) {
	got := ByTopic([]Guide{{Topic: "t"}}, "t")
	if len(got) != 1 {
		t.Fatal(got)
	}
}
