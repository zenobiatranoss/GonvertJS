package decisions

// Status represents an ADR status.
type Status string

const (
	StatusProposed   Status = "proposed"
	StatusAccepted   Status = "accepted"
	StatusSuperseded Status = "superseded"
)

// Record is an architecture decision record.
type Record struct {
	ID       string
	Title    string
	Status   Status
	Context  string
	Decision string
}
