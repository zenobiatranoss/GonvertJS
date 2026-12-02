package shims

// Status describes shim implementation status.
type Status string

const (
	StatusImplemented Status = "implemented"
	StatusPartial     Status = "partial"
	StatusStub        Status = "stub"
	StatusMissing     Status = "missing"
)
