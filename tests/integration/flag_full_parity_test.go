package integration_test

import "testing"

func TestFlagFullAPIParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"flag"
	"fmt"
)

type textValue struct{ Text string }

func (t *textValue) UnmarshalText(data []byte) error {
	t.Text = string(data)
	return nil
}

func (t textValue) MarshalText() ([]byte, error) {
	return []byte(t.Text), nil
}

func (t textValue) String() string {
	return t.Text
}

type custom struct{ Value string }

func (c *custom) String() string {
	return c.Value
}

func (c *custom) Set(text string) error {
	c.Value = text
	return nil
}

func (c *custom) Get() any {
	return c.Value
}

func main() {
	var handling flag.ErrorHandling = flag.ContinueOnError
	var fs *flag.FlagSet = flag.NewFlagSet("extra", handling)
	fs.String("unused", "u", "unused")
	fmt.Println(fs.Name(), fs.ErrorHandling())

	var text textValue
	flag.String("name", "start", "a \x60name\x60 to print")
	flag.TextVar(&text, "text", textValue{Text: "default"}, "a \x60text\x60 to read")
	var customValue custom
	customValue.Value = "initial"
	var getter flag.Getter = &customValue
	flag.Var(getter, "custom", "a \x60custom\x60 value")
	flag.Func("call", "call the function", func(value string) error {
		fmt.Println("callback", value)
		return nil
	})
	flag.BoolFunc("toggle", "toggle the function", func(value string) error {
		fmt.Println("toggle", value)
		return nil
	})
	err := flag.CommandLine.Parse([]string{"-name=go", "-text=read", "-custom=changed", "-call=now", "-toggle", "tail"})
	fmt.Println("parse", err)
	fmt.Println("args", flag.Arg(0), flag.Args(), flag.NArg(), flag.NFlag())

	name := flag.Lookup("name")
	var asFlag *flag.Flag = name
	var asValue flag.Value = name.Value
	fmt.Println("flag", asFlag.Name, asFlag.DefValue, asValue.String())
	usageName, usageText := flag.UnquoteUsage(name)
	boolName, boolUsage := flag.UnquoteUsage(flag.Lookup("toggle"))
	funcName, funcUsage := flag.UnquoteUsage(flag.Lookup("call"))
	fmt.Println("usage", usageName, usageText)
	fmt.Println("bool usage", boolName, boolUsage)
	fmt.Println("func usage", funcName, funcUsage)
	fmt.Println("text", text.Text, flag.Lookup("text").DefValue, flag.Lookup("text").Value.String())
	fmt.Println("custom", customValue.Value, getter.Get())
	fmt.Println("help", flag.ErrHelp)

	helpErr := flag.NewFlagSet("help", flag.ContinueOnError).Parse([]string{"-h"})
	fmt.Println("help error", helpErr == flag.ErrHelp)
}
`)
}

func TestFlagErrorAndUsageParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"strings"
)

type reject struct{}

func (r *reject) Set(text string) error {
	if text == "bad" {
		return errors.New("rejected")
	}

	return nil
}

func (r *reject) String() string {
	return "reject"
}

func (r *reject) Get() any {
	return "reject"
}

func main() {
	for _, args := range [][]string{
		{"-call"},
		{"-call=bad"},
		{"-toggle"},
		{"-toggle=false"},
		{"-custom=bad"},
		{"-custom=good"},
		{"-nope"},
	} {
		var out bytes.Buffer
		fs := flag.NewFlagSet("errors", flag.ContinueOnError)
		fs.SetOutput(&out)
		fs.Func("call", "call the function", func(value string) error {
			if value == "bad" {
				return errors.New("callback failed")
			}

			return nil
		})
		fs.BoolFunc("toggle", "toggle the function", func(value string) error {
			if value == "true" {
				return errors.New("toggle failed")
			}

			return nil
		})
		var custom reject
		fs.Var(&custom, "custom", "custom value")

		err := fs.Parse(args)
		fmt.Printf("%v %q\n", err, strings.TrimSpace(out.String()))
	}
}
`)
}
