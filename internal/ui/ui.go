package ui

import (
	"fmt"
	"os"
)

var useColor bool

func init() {
	fi, _ := os.Stdout.Stat()
	isTTY := (fi.Mode() & os.ModeCharDevice) != 0
	useColor = isTTY || os.Getenv("ZEN_COLOR") == "1"
}

func c(code, text string) string {
	if !useColor {
		return text
	}
	return code + text + "\033[0m"
}

// Success prints a green check mark followed by the message.
func Success(format string, args ...any) {
	fmt.Println(c("\033[1;32m", "✓") + " " + fmt.Sprintf(format, args...))
}

// Info prints a cyan arrow followed by the message.
func Info(format string, args ...any) {
	fmt.Println(c("\033[1;36m", "→") + " " + fmt.Sprintf(format, args...))
}

// Warn prints a yellow exclamation followed by the message.
func Warn(format string, args ...any) {
	fmt.Println(c("\033[1;33m", "!") + " " + fmt.Sprintf(format, args...))
}

// Error prints a red X followed by the message to stderr.
func Error(format string, args ...any) {
	fmt.Fprintln(os.Stderr, c("\033[1;31m", "✗")+" "+fmt.Sprintf(format, args...))
}

func Bold(text string) string {
	return c("\033[1m", text)
}

func Dim(text string) string {
	return c("\033[2m", text)
}

func Green(text string) string {
	return c("\033[32m", text)
}

func Cyan(text string) string {
	return c("\033[36m", text)
}
