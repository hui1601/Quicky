package main

import (
	"errors"
	"strings"
	"testing"
)

func TestUsageErrorsAndExitCodes(t *testing.T) {
	if got := exitCode(nil); got != 0 {
		t.Fatalf("exitCode(nil) = %d, want 0", got)
	}
	if got := exitCode(errors.New("boom")); got != 1 {
		t.Fatalf("exitCode(runtime error) = %d, want 1", got)
	}
	err := usagef("usage: quicky device <mac> %s", "bogus")
	if got := exitCode(err); got != 2 {
		t.Fatalf("exitCode(usage error) = %d, want 2", got)
	}
	if !isUsageError(err) {
		t.Fatal("usagef result is not a usage error")
	}
	if !strings.Contains(err.Error(), "usage: quicky device") {
		t.Fatalf("unexpected usage message %q", err.Error())
	}
	if got := checkArgs([]string{"x"}, 2, 2, "cmd <a> <b>"); got == nil || exitCode(got) != 2 {
		t.Fatalf("checkArgs returned %v", got)
	}
}

func TestRawCommand(t *testing.T) {
	action, err := rawCommand([]string{"2f", "01", "02"})
	if err != nil {
		t.Fatalf("rawCommand valid input: %v", err)
	}
	if action == nil {
		t.Fatal("rawCommand returned a nil action")
	}
	for _, in := range [][]string{nil, {""}, {"0x1"}} {
		if _, err := rawCommand(in); err == nil {
			t.Fatalf("rawCommand(%v) expected a usage error", in)
		}
	}
}

func TestDeviceCommandsListed(t *testing.T) {
	seen := make(map[string]bool)
	for _, group := range deviceCommandGroups {
		for _, name := range group.Names {
			if seen[name] {
				t.Fatalf("command %q listed more than once in help groups", name)
			}
			seen[name] = true
			spec, ok := deviceCommands[name]
			if !ok {
				t.Fatalf("help lists unknown command %q", name)
			}
			if spec.usage == "" || spec.summary == "" || spec.build == nil {
				t.Fatalf("command %q has an incomplete specification", name)
			}
		}
	}
	for name := range deviceCommands {
		if !seen[name] {
			t.Fatalf("command %q is missing from the help groups", name)
		}
	}
}
