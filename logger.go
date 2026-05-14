package gowbem

import (
	"fmt"
	"log"
)

var loggerEnabled bool = false

func SetLoggerEnabled(enabled bool) {
	loggerEnabled = enabled
}

func IsLoggerEnabled() bool {
	return loggerEnabled
}

func loggerPrint(format string, args ...interface{}) {
	if true == loggerEnabled {
		log.Print(fmt.Sprintf(format, args...))
	}
}
