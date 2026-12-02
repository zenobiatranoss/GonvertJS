package scheduler

// TaskState represents the runtime state of a task.
type TaskState string

const (
	TaskReady   TaskState = "ready"
	TaskRunning TaskState = "running"
	TaskBlocked TaskState = "blocked"
	TaskDone    TaskState = "done"
)

// Task describes a schedulable goroutine.
type Task struct {
	ID    int64
	Name  string
	State TaskState
}
