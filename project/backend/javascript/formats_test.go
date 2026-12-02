package javascript

import "testing"

func TestFormats(t *testing.T) {
	if len(Formats()) != 2 {
		t.Fatal(Formats())
	}
}
