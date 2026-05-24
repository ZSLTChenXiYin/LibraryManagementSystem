package errors

import (
	"fmt"
	"runtime"
)

const (
	STRING_NON_STANDARD_ERROR = "%s %d: %v"
)

func NewNonStandardError(err error) error {
	pc, _, line, ok := runtime.Caller(1)
	if !ok {
		return nil
	}

	func_name := runtime.FuncForPC(pc).Name()

	return fmt.Errorf(STRING_NON_STANDARD_ERROR, func_name, line, err)
}
