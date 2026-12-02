package packages

import "testing"

func TestSummarize(t *testing.T) {
	r := Summarize([]PackageStatus{
		{Name: "fmt", Status: StatusSupported},
		{Name: "reflect", Status: StatusPartial},
		{Name: "syscall", Status: StatusUnsupported},
	})
	if r.Supported != 1 || r.Partial != 1 || r.Unsupported != 1 {
		t.Fatalf("unexpected: %#v", r)
	}
}
