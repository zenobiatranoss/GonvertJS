package incidents

import "testing"

func TestIncidentTitle(t *testing.T) {
	i := Incident{Title: "t"}
	if i.Title != "t" {
		t.Fatalf("%#v", i)
	}
}
