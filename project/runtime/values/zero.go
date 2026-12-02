package values

// ZeroValue returns a zero descriptor for a kind.
func ZeroValue(kind Kind) Value {
	return Value{Kind: kind}
}
