package comparisons

import "testing"

func TestSubjects(t *testing.T) {
	if Subjects([]Comparison{{Subject: "s"}})[0] != "s" {
		t.Fatal("bad")
	}
}
