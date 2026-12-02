package scheduler

// Runtime coordinates scheduler state.
type Runtime struct {
	Queue Queue
}

// NewRuntime creates a runtime scheduler.
func NewRuntime() *Runtime { return &Runtime{} }
