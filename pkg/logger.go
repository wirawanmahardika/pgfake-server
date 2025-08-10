package pkg

import (
	"os"

	"github.com/sirupsen/logrus"
)

var Logger = GetLogger()

func GetLogger() *logrus.Logger {
	if err := os.MkdirAll("logs", os.ModePerm); err != nil {
		panic(err)
	}

	loggerFile, err := os.OpenFile("logs/app.json", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0666)
	if err != nil {
		panic(err)
	}

	logger := logrus.New()
	logger.SetLevel(logrus.InfoLevel)
	logger.SetFormatter(&logrus.JSONFormatter{})
	logger.SetOutput(loggerFile)

	return logger
}
