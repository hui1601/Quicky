package main

import (
	"errors"
	"fmt"
)

// usageError marks invalid command usage (exit code 2) as opposed to a
// runtime failure such as a failed connection or write (exit code 1).
type usageError struct {
	msg string
}

func (e usageError) Error() string { return e.msg }

func usagef(format string, args ...any) error {
	return usageError{msg: fmt.Sprintf(format, args...)}
}

func isUsageError(err error) bool {
	var ue usageError
	return errors.As(err, &ue)
}

func exitCode(err error) int {
	if err == nil {
		return 0
	}
	if isUsageError(err) {
		return 2
	}
	return 1
}

// checkArgs validates the positional argument count for a device command.
// max < 0 means "unbounded".
func checkArgs(args []string, min, max int, usage string) error {
	if len(args) < min || (max >= 0 && len(args) > max) {
		return usagef("usage: quicky device <mac> %s", usage)
	}
	return nil
}
