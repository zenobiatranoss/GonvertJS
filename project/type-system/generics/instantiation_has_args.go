package generics

// HasArgs reports whether instantiation has args.
func (i Instantiation) HasArgs() bool { return len(i.Args) > 0 }
