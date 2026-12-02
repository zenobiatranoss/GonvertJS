package internal

// StageNames returns all stage names.
func StageNames() []Stage {
	return []Stage{StageParse, StageCheck, StageLower, StageEmit, StageRuntime}
}
