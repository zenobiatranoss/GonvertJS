package javascript

import "testing"

func TestModuleCommonJS(t *testing.T) {
	if FormatCommonJS == "" {
		t.Fatal("empty")
	}
}
