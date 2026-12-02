package scheduler

import "testing"

type noopSched struct{}

func (noopSched) Enqueue(Task) {}
func (noopSched) Run() error   { return nil }
func TestScheduler(t *testing.T) {
	var s Scheduler = noopSched{}
	s.Enqueue(Task{})
	if err := s.Run(); err != nil {
		t.Fatal(err)
	}
}
