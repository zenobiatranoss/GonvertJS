package integration_test

import "testing"

func TestChannelDirectionConversionParity(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

func main() {
	c := make(chan int, 2)
	var receive <-chan int = c
	var send chan<- int = c
	send <- 7
	send <- 9
	fmt.Println(<-receive, <-receive)
	close(c)
}`)
}
