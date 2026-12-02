package javascript

import "testing"

func TestModuleFormats(t *testing.T) {
	if FormatCommonJS == "" || FormatESM == "" {
		t.Fatal("expected module formats")
	}
	if FormatCommonJS == FormatESM {
		t.Fatal("formats must differ")
	}
}
