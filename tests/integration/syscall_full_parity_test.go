package integration_test

import (
	"runtime"
	"testing"
)

func TestSyscallFullAPIParity(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("syscall constants and signal numbers in the JS runtime follow Linux")
	}
	runParityTest(t, `package main

import (
	"fmt"
	"syscall"
)

func main() {
	fmt.Println("constants", syscall.AF_INET, syscall.SOCK_STREAM, syscall.IPPROTO_TCP, syscall.O_RDONLY, syscall.O_CREAT, 0, 1, 2)
	fmt.Println("errors", int(syscall.Errno(22)), int(syscall.Errno(2)), int(syscall.Errno(1)), int(syscall.Errno(13)), syscall.EINVAL.Error(), syscall.ENOENT.Error())
	fmt.Println("signals", int(syscall.SIGHUP), int(syscall.SIGINT), int(syscall.SIGQUIT), int(syscall.SIGABRT), int(syscall.SIGKILL), int(syscall.SIGUSR1), int(syscall.SIGUSR2), int(syscall.SIGCHLD), int(syscall.SIGPIPE), int(syscall.SIGALRM), int(syscall.SIGTERM))
	fmt.Println("signal text", syscall.SIGHUP.String(), syscall.SIGINT.String(), syscall.Signal(0).String(), syscall.Signal(99).String())
	fmt.Println("pid", syscall.Getpid() > 0)
	fmt.Println("kill", syscall.Kill(0, 0))

	var stat syscall.Stat_t
	var usage syscall.Rusage
	var rlimit syscall.Rlimit
	fmt.Printf("types %T %T %T\n", stat, usage, rlimit)
}`)
}
