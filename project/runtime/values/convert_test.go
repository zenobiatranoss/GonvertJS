package values

import "testing"

type noopConverter struct{}

func (noopConverter) ToRuntime(input any) (BoxedValue, error) {
	return BoxedValue{Concrete: input}, nil
}
func (noopConverter) FromRuntime(input BoxedValue) (any, error) { return input.Concrete, nil }

func TestConverter(t *testing.T) {
	var c Converter = noopConverter{}
	v, err := c.ToRuntime(1)
	if err != nil || v.Concrete.(int) != 1 {
		t.Fatalf("unexpected: %#v %v", v, err)
	}
}
