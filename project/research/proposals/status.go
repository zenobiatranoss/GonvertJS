package proposals

// Status describes proposal status.
type Status string

const (
	StatusDraft    Status = "draft"
	StatusReview   Status = "review"
	StatusAccepted Status = "accepted"
	StatusRejected Status = "rejected"
)
