package integration_test

import "testing"

func TestTimeNamedTypeParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"time"
)

func main() {
	var month time.Month = time.January
	var weekday time.Weekday = time.Monday
	var duration time.Duration = time.Second
	var moment time.Time = time.Unix(0, 0).UTC()
	var zone *time.Location = time.UTC
	var timer *time.Timer = time.NewTimer(time.Hour)
	var ticker *time.Ticker = time.NewTicker(time.Hour)
	var parseError *time.ParseError = nil

	fmt.Println(month, weekday, duration, moment.Year(), zone.String() == "UTC")
	fmt.Println(timer != nil, ticker != nil, parseError == nil)

	timer.Stop()
	ticker.Stop()
}
`)
}
