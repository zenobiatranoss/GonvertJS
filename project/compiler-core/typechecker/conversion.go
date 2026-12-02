package typechecker

import "go/types"

// ConversionKind describes a type conversion category.
type ConversionKind string

const (
	ConversionIdentity ConversionKind = "identity"
	ConversionNumeric  ConversionKind = "numeric"
	ConversionString   ConversionKind = "string"
	ConversionPointer  ConversionKind = "pointer"
	ConversionUnsafe   ConversionKind = "unsafe"
	ConversionInvalid  ConversionKind = "invalid"
)

// ClassifyConversion returns the conversion kind between two types.
func ClassifyConversion(from, to types.Type) ConversionKind {
	if types.Identical(from, to) {
		return ConversionIdentity
	}
	if from == nil || to == nil {
		return ConversionInvalid
	}
	return ConversionInvalid
}
