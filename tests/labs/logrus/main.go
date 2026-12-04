package main

import (
	"os"

	"github.com/sirupsen/logrus"
)

func main() {
	logger := logrus.New()
	logger.SetOutput(os.Stdout)
	logger.SetFormatter(&logrus.TextFormatter{DisableTimestamp: true, DisableColors: true})
	logger.WithFields(logrus.Fields{"b": 2, "a": 1, "msg2": "x"}).Info("hello")
	logger.WithField("err", "bad").Warn("careful")
}
