package integration_test

import "testing"

func TestContextPackageParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

type key string

func main() {
	base := context.Background()
	fmt.Println(base.Err(), base.Done() == nil, base.Value("x") == nil)

	_, hasDeadline := base.Deadline()
	fmt.Println(hasDeadline, context.Canceled.Error(), context.DeadlineExceeded.Error())

	ctx, cancel := context.WithCancel(base)
	var typed context.Context = ctx
	var cancelFunc context.CancelFunc = cancel
	stop := context.AfterFunc(ctx, func() {})
	fmt.Println(stop(), typed.Value("x") == nil)
	cancelFunc()
	fmt.Println(typed.Err() == context.Canceled, context.Cause(typed) == context.Canceled)

	valueCtx := context.WithValue(base, key("name"), "value")
	fmt.Println(valueCtx.Value(key("name")), valueCtx.Value("name"))

	cause := errors.New("stopped")
	causeCtx, cancelCause := context.WithCancelCause(valueCtx)
	var typedCancel context.CancelCauseFunc = cancelCause
	typedCancel(cause)
	fmt.Println(causeCtx.Err() == context.Canceled, context.Cause(causeCtx) == cause)
	fmt.Println(causeCtx.Value(key("name")), context.Cause(context.WithoutCancel(causeCtx)) == nil)

	timeoutCtx, cancelTimeout := context.WithTimeout(base, time.Hour)
	defer cancelTimeout()
	_, hasTimeoutDeadline := timeoutCtx.Deadline()
	fmt.Println(timeoutCtx.Err(), hasTimeoutDeadline)

	timeoutCauseCtx, cancelTimeoutCause := context.WithTimeoutCause(base, time.Hour, cause)
	defer cancelTimeoutCause()
	fmt.Println(timeoutCauseCtx.Err(), context.Cause(timeoutCauseCtx) == nil)

	deadlineCtx, cancelDeadline := context.WithDeadline(base, time.Now().Add(time.Hour))
	defer cancelDeadline()
	_, hasDeadline2 := deadlineCtx.Deadline()
	fmt.Println(deadlineCtx.Err(), hasDeadline2)

	deadlineCauseCtx, cancelDeadlineCause := context.WithDeadlineCause(base, time.Now().Add(time.Hour), cause)
	defer cancelDeadlineCause()
	fmt.Println(deadlineCauseCtx.Err(), context.Cause(deadlineCauseCtx) == nil)

	expired, cancelExpired := context.WithDeadline(base, time.Now().Add(-time.Hour))
	defer cancelExpired()
	fmt.Println(expired.Err() == context.DeadlineExceeded, context.Cause(expired) == context.DeadlineExceeded)

	detached := context.WithoutCancel(causeCtx)
	fmt.Println(detached.Err(), detached.Done() == nil, detached.Value(key("name")))
}
`)
}
