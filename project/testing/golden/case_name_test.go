package golden

import "testing"

func TestCaseName(t *testing.T) {
	c := Case{Name: "n"}
	if c.Name != "n" {
		t.Fatalf("%#v", c)
	}
}
