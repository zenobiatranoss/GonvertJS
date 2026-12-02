package ci

// RequiredCount returns required gate count.
func RequiredCount(items []Gate) int { return len(RequiredGates(items)) }
