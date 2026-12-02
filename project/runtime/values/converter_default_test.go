package values

import "testing"

type idConv struct{}

func (idConv) ToRuntime(input any) (BoxedValue, error)   { return BoxedValue{Concrete: input}, nil }
func (idConv) FromRuntime(input BoxedValue) (any, error) { return input.Concrete, nil }
func TestIdConverter(t *testing.T) {
	var c Converter = idConv{}
	v, _ := c.FromRuntime(BoxedValue{Concrete: "a"})
	if v.(string) != "a" {
		t.Fatal(v)
	}
}
