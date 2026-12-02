package packages

import "testing"

func TestFilterByStatus(t *testing.T) {
	items := []PackageStatus{
		{Name: "fmt", Status: StatusSupported},
		{Name: "reflect", Status: StatusPartial},
		{Name: "syscall", Status: StatusUnsupported},
	}
	got := FilterByStatus(items, StatusPartial)
	if len(got) != 1 || got[0].Name != "reflect" {
		t.Fatalf("unexpected result: %#v", got)
	}
}
