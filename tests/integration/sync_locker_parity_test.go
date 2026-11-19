package integration_test

import "testing"

func TestSyncLockerInterfaceParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"sync"
)

func lockAndUnlock(locker sync.Locker) {
	locker.Lock()
	locker.Unlock()
}

func main() {
	var mu sync.Mutex
	var locker sync.Locker = &mu
	lockAndUnlock(locker)
	mu.Lock()
	mu.Unlock()
	fmt.Println("done")
}
`)
}
