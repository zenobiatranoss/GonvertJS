package scheduler

// Waiter represents a blocked operation that can be resumed.
type Waiter struct {
	TaskID int64
	Reason string
}
