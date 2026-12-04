package main

import (
	"fmt"
	"github.com/spf13/viper"
	"strings"
)

func main() {
	v := viper.New()
	v.SetConfigType("yaml")
	v.ReadConfig(strings.NewReader("a: 1\nb: hello\n"))
	fmt.Println(v.GetInt("a"), v.GetString("b"))
}
