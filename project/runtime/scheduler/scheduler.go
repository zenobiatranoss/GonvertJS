package scheduler

// Scheduler runs ready tasks.
type Scheduler interface {
	Enqueue(task Task)
	Run() error
}
