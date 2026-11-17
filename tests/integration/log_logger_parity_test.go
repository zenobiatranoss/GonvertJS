package integration_test

import "testing"

func TestLogLoggerValueParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"bytes"
	"fmt"
	"log"
)

func main() {
	var logger log.Logger
	fmt.Println(logger.Flags(), logger.Prefix(), logger.Writer() != nil)

	var out bytes.Buffer
	logger.SetOutput(&out)
	logger.Print("zero")
	logger.Printf("n=%d", 7)
	logger.Println("x", 2)
	logger.Output(0, "out")
	fmt.Printf("out=%q\n", out.String())

	logger.SetPrefix("P: ")
	logger.SetFlags(0)
	fmt.Println(logger.Flags(), logger.Prefix())

	var made bytes.Buffer
	other := log.New(&made, "N: ", 0)
	other.Println("made")
	fmt.Printf("made=%q\n", made.String())

	var standard bytes.Buffer
	log.SetOutput(&standard)
	log.SetFlags(0)
	log.SetPrefix("D: ")
	defaultLogger := log.Default()
	defaultLogger.Print("default")
	fmt.Printf("standard=%q\n", standard.String())
	fmt.Println(defaultLogger.Flags(), defaultLogger.Prefix(), defaultLogger.Writer() != nil)
}
`)
}
