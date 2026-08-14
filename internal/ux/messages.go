package ux

import (
	"fmt"
	"io"
	"os"
)

type color string

const (
	reset  color = "\033[0m"
	red    color = "\033[31m"
	yellow color = "\033[33m"
	gray   color = "\033[90m"
)

func Misuse(out io.Writer, message string) {
	fmt.Fprintf(out, "%smisuse%s: %s\n", yellow, reset, message)
	os.Exit(1)
}

func Fatal(out io.Writer, message string, err error) {
	fmt.Fprintf(out, "%sfatal%s: %s - %s\n", red, reset, message, err.Error())
	os.Exit(1)
}

func Warning(out io.Writer, message string, err error) {
	fmt.Fprintf(out, "%swarning%s: %s - %s\n", gray, reset, message, err.Error())
}
