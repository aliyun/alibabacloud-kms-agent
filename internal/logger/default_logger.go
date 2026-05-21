package logger

import (
	"fmt"
	"os"
)

type DefaultLogger struct {
}

func NewDefaultLogger() (Wrapper, error) {
	return &DefaultLogger{}, nil
}

func (d DefaultLogger) Debug(format string, v ...interface{}) {
	_, _ = fmt.Fprintf(os.Stderr, "[Debug] "+format+"\n", v...)
}

func (d DefaultLogger) Info(format string, v ...interface{}) {
	_, _ = fmt.Fprintf(os.Stderr, "[Info] "+format+"\n", v...)
}

func (d DefaultLogger) Warn(format string, v ...interface{}) {
	_, _ = fmt.Fprintf(os.Stderr, "[Warn] "+format+"\n", v...)
}

func (d DefaultLogger) Error(format string, v ...interface{}) {
	_, _ = fmt.Fprintf(os.Stderr, "[Error] "+format+"\n", v...)
}
