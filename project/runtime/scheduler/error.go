package scheduler

import "fmt"

// TaskError describes a task execution error.
type TaskError struct {
	TaskID int64
	Reason string
}

func (e *TaskError) Error() string {
	return fmt.Sprintf("task %d: %s", e.TaskID, e.Reason)
}
