package main

import (
	"fmt"
	"github.com/go-viper/mapstructure/v2"
)

type C struct {
	Name string `mapstructure:"name"`
	Age  int    `mapstructure:"age"`
}

func main() {
	var c C
	err := mapstructure.Decode(map[string]interface{}{"name": "A", "age": 3}, &c)
	fmt.Println(c, err)
}
