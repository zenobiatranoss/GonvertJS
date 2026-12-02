package maintenance

// HasSchedule reports whether task has schedule.
func (t Task) HasSchedule() bool { return t.Schedule != "" }
