package values

// AllKinds returns known runtime value kinds.
func AllKinds() []Kind {
	return []Kind{KindBool, KindNumber, KindString, KindObject, KindArray, KindFunction, KindInterface, KindPointer}
}
