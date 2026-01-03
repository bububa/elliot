package errors

import (
	"fmt"
	"io"
	"reflect"
)

// Copied from fmt/print.go.
const (
	percentBangString = "%!"
	nilAngleString    = "<nil>"
	badPrecString     = "%!(BADPREC)"
)

const (
	stackTraceHelp     = "stack trace (most recent call first):\n"
	multipleErrorsHelp = "the above error joins errors:\n"
	causeHelp          = "the above error was caused by the following error:\n"
)

// Similar to one in fmt/print.go.
func badVerb(s fmt.State, verb rune, arg interface{}) {
	_, _ = io.WriteString(s, percentBangString)
	_, _ = io.WriteString(s, string([]rune{verb}))
	_, _ = io.WriteString(s, "(")
	if arg != nil {
		_, _ = io.WriteString(s, reflect.TypeOf(arg).String())
		_, _ = io.WriteString(s, "=")
		fmt.Fprintf(s, "%v", arg)
	} else {
		_, _ = io.WriteString(s, nilAngleString)
	}
	_, _ = io.WriteString(s, ")")
}
