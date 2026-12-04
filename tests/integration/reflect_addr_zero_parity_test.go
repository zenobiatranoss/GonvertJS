package integration_test

import "testing"

func TestReflectValueAddrAndZeroInterfaceParity(t *testing.T) {
	source := `package main
import ("fmt"; "reflect")
type S struct { A int; b int }
func main() {
        v := reflect.ValueOf(S{A: 1, b: 2})
        fmt.Println(v.CanAddr())
        fmt.Println(v.Field(0).CanAddr(), v.Field(0).CanInterface())
        fmt.Println(v.Field(1).CanAddr(), v.Field(1).CanInterface())
        var z reflect.Value
        func() {
                defer func() { if r := recover(); r != nil { fmt.Println("panic") } }()
                z.CanInterface()
        }()
        fmt.Println(z.IsValid())
}
`
	runParityTest(t, source)
}
