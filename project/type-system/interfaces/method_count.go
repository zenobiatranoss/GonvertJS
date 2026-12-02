package interfaces

// MethodCount returns method count.
func MethodCount(set MethodSet) int { return len(set.Methods) }
