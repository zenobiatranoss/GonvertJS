package internal

// HasStage reports whether a stage exists in the list.
func HasStage(stages []Stage, stage Stage) bool {
	for _, s := range stages {
		if s == stage {
			return true
		}
	}
	return false
}
