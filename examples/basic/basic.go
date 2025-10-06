package main

import (
	"logger"
	"os"
)

func main() {
	logger.Setup(logger.Config{
		Verbosity: 1,
		MaskFunc: func(key string, value any) any {
			switch key {
			case "password":
				return "REDACTED"
			}
			return value
		},
		Writer: os.Stdout,
		MetaData: map[string]any{
			"pid": os.Getpid(),
		},
	})

}
