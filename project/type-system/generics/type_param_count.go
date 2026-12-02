package generics

// TypeParamCount returns instantiation arg count.
func (i Instantiation) ArgCount() int { return len(i.Args) }
