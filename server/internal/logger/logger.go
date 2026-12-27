package logger

import (
	"log"
	"os"
)

const (
	green = "\033[32m"
	red   = "\033[31m"
	reset = "\033[0m"
)

var useColor = os.Getenv("NO_COLOR") == ""

func tag(name, color string) string {
	if !useColor {
		return "[" + name + "]"
	}
	return color + "[" + name + "]" + reset
}

func Info(msg string) {
	log.Println(msg)
}

func Success(msg string) {
	log.Println(tag("success", green), msg)
}

func Failed(msg string, err error) {
	if err != nil {
		log.Println(tag("failed", red), msg+":", err)
		return
	}
	log.Println(tag("failed", red), msg)
}

func Fatal(msg string, err error) {
	Failed(msg, err)
	os.Exit(1)
}
