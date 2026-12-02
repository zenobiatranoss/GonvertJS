package versioning

import "testing"

func TestParse(t *testing.T) {
	v, err := Parse("1.2.3")
	if err != nil || v.String() != "1.2.3" {
		t.Fatalf("got %v %v", v, err)
	}
	if _, err := Parse("bad"); err == nil {
		t.Fatal("expected error")
	}
}
