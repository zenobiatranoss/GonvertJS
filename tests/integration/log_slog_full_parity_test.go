package integration_test

import "testing"

func TestLogSlogFullAPIParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"time"
)

type valued struct{}

func (valued) LogValue() slog.Value { return slog.StringValue("custom") }

func main() {
	fmt.Printf("types %T %T %T %T %T %T\n", slog.Attr{}, slog.Record{}, slog.Value{}, slog.LevelVar{}, slog.HandlerOptions{}, slog.Source{})
	fmt.Printf("zero handlers %T %T\n", slog.TextHandler{}, slog.JSONHandler{})

	var discard slog.Handler = slog.DiscardHandler
	fmt.Println("discard", discard.Enabled(context.Background(), slog.LevelDebug), discard.Enabled(context.Background(), slog.LevelError))
	fmt.Println("discard handle", discard.Handle(context.Background(), slog.Record{}))
	fmt.Println("discard with", discard.WithAttrs([]slog.Attr{slog.Int("a", 1)}) == discard, discard.WithGroup("g") == discard)
	logger := slog.New(discard)
	logger.Info("hidden", "x", 1)
	fmt.Println("discard logger", logger.Enabled(context.Background(), slog.LevelInfo))

	attr := slog.Attr{Key: "k", Value: slog.StringValue("v")}
	fmt.Printf("attr %v %q %v %v\n", attr, attr.String(), attr.Value.Kind(), attr.Equal(slog.String("k", "v")))
	zero := slog.Value{}
	fmt.Printf("value %v %v %v\n", zero.Kind(), zero.String(), zero.Equal(slog.AnyValue(nil)))

	record := slog.Record{}
	record.Add("a", 1)
	record.AddAttrs(slog.String("b", "c"))
	fmt.Println("record", record.NumAttrs(), record.Message, record.Level, record.Time.IsZero())
	record.Attrs(func(a slog.Attr) bool {
		fmt.Println("visit", a.Key, a.Value.String())
		return true
	})

	var levelVar slog.LevelVar
	levelVar.Set(slog.LevelWarn)
	fmt.Println("levelvar", levelVar.Level(), levelVar.String())

	var leveler slog.Leveler = &levelVar
	fmt.Println("leveler", leveler.Level(), slog.LevelInfo.String(), slog.KindString.String())
	marshaled, err := slog.LevelError.MarshalJSON()
	fmt.Printf("level json %s %v\n", marshaled, err)

	source := slog.Source{Function: "main.f", File: "x.go", Line: 7}
	fmt.Println("source", source.Function, source.File, source.Line, fmt.Sprint(source))

	var spec slog.LogValuer = valued{}
	fmt.Println("valuer", spec.LogValue().String())

	var opts slog.HandlerOptions
	opts.Level = slog.LevelDebug
	opts.AddSource = true
	var buffer bytes.Buffer
	withOptions := slog.New(slog.NewTextHandler(&buffer, &opts))
	withOptions.Debug("opts", "n", 2)
	fmt.Println("options text", buffer.String() != "")

	buffer.Reset()
	jsonLogger := slog.New(slog.NewJSONHandler(&buffer, &slog.HandlerOptions{Level: slog.LevelInfo}))
	jsonLogger.Info("json", slog.Group("g", "x", 1))
	fmt.Println("options json", buffer.String() != "")

	fmt.Println("time key", slog.TimeKey, slog.LevelKey, slog.MessageKey, slog.SourceKey)
	_ = time.Time{}
}`)
}
