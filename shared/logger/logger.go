package logger

import (
	"os"

	"github.com/sirupsen/logrus"
)

func New(serviceName string) *logrus.Entry {
	log := logrus.New()
	log.SetOutput(os.Stdout)
	log.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat: "2006-01-02T15:04:05.000Z07:00",
		FieldMap: logrus.FieldMap{
			logrus.FieldKeyTime: "ts",
			logrus.FieldKeyMsg:  "msg",
		},
	})
	log.SetLevel(logrus.DebugLevel)

	return log.WithField("service", serviceName)
}
