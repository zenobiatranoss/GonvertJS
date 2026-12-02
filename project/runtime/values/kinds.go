package values

// Kinds returns known value kinds.
func Kinds() []Kind {
	return []Kind{KindBool, KindNumber, KindString, KindObject, KindArray, KindFunction, KindInterface, KindPointer}
}
