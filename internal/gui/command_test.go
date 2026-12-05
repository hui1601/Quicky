package gui

import (
	"errors"
	"strings"
	"testing"

	quicky "github.com/hui1601/Quicky/lib"
)

func TestValidateCommandValid(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want Command
	}{
		{"anc", []string{"off"}, ancCommand{mode: quicky.NoiseCancelOff}},
		{"anc", []string{"transparency"}, ancCommand{mode: quicky.NoiseCancelTransparency}},
		{"anc-custom", []string{"silent", "3", "0"}, ancCustomCommand{scene: 0x02, level: 3}},
		{"anc-custom", []string{"transparency", "7", "128"}, ancCustomCommand{scene: 0x0A, level: 7, depth: 128}},
		{"latency", []string{"on"}, latencyCommand{on: true}},
		{"low-latency", []string{"off"}, latencyCommand{on: false}},
		{"volume", []string{"0", "100"}, volumeCommand{left: 0, right: 100}},
		{"rename", []string{"My", "Buds"}, renameCommand{name: "My Buds"}},
		{"reset", nil, resetCommand{}},
		{"battery", nil, batteryRefresh{}},
		{"version", nil, versionRefresh{}},
		{"refresh", nil, allRefresh{}},
		{"monitoring", []string{"255"}, monitoringCommand{value: 255}},
	}
	for _, tc := range tests {
		got, err := ValidateCommand(tc.name, tc.args)
		if err != nil {
			t.Errorf("ValidateCommand(%q, %v) error: %v", tc.name, tc.args, err)
			continue
		}
		if got != tc.want {
			t.Errorf("ValidateCommand(%q, %v) = %#v, want %#v", tc.name, tc.args, got, tc.want)
		}
	}
}

func TestCommandNameAndDescription(t *testing.T) {
	tests := []struct {
		command      Command
		wantName     string
		wantDescribe string
	}{
		{ancCommand{mode: quicky.NoiseCancelANC}, "anc", "anc (1)"},
		{ancCustomCommand{scene: 0x0A, level: 7, depth: 128}, "anc-custom", "anc-custom (scene=10 level=7 depth=128)"},
		{latencyCommand{on: true}, "latency", "latency true"},
		{volumeCommand{left: 10, right: 20}, "volume", "volume L=10 R=20"},
		{renameCommand{name: "Buds"}, "rename", "rename to Buds"},
		{resetCommand{}, "reset", "reset"},
		{monitoringCommand{value: 5}, "monitoring", "monitoring (5)"},
		{batteryRefresh{}, "battery", "battery refresh"},
		{versionRefresh{}, "version", "version refresh"},
		{allRefresh{}, "refresh", "battery and version refresh"},
	}
	for _, tc := range tests {
		if got := tc.command.Name(); got != tc.wantName {
			t.Errorf("%T.Name() = %q, want %q", tc.command, got, tc.wantName)
		}
		if got := tc.command.Describe(); got != tc.wantDescribe {
			t.Errorf("%T.Describe() = %q, want %q", tc.command, got, tc.wantDescribe)
		}
	}
}

func TestExecuteDispatchesRefreshAndDevicePaths(t *testing.T) {
	session := NewSession(0)
	for _, command := range []Command{batteryRefresh{}, versionRefresh{}, allRefresh{}} {
		if err := session.Execute(command); !errors.Is(err, ErrNotConnected) {
			t.Errorf("Execute(%T) = %v, want ErrNotConnected", command, err)
		}
	}
	if err := session.Execute(ancCommand{mode: quicky.NoiseCancelANC}); !errors.Is(err, ErrNotConnected) {
		t.Errorf("Execute(ancCommand) = %v, want ErrNotConnected", err)
	}
}

func TestValidateCommandInvalid(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{"", nil},
		{"nope", nil},
		{"anc", nil},
		{"anc", []string{"bass"}},
		{"anc", []string{"off", "extra"}},
		{"anc-custom", []string{"silent"}},
		{"anc-custom", []string{"loud", "1"}},
		{"anc-custom", []string{"silent", "4"}},
		{"anc-custom", []string{"transparency", "8"}},
		{"anc-custom", []string{"silent", "1", "255"}},
		{"anc-custom", []string{"silent", "1", "0", "extra"}},
		{"latency", []string{"maybe"}},
		{"latency", nil},
		{"volume", []string{"101", "0"}},
		{"volume", []string{"-1", "0"}},
		{"volume", []string{"10"}},
		{"rename", nil},
		{"rename", []string{"   "}},
		{"rename", []string{strings.Repeat("x", 31)}},
		{"rename", []string{"bad\nname"}},
		{"reset", []string{"now"}},
		{"monitoring", []string{"256"}},
		{"monitoring", []string{"x"}},
	}
	for _, tc := range tests {
		if _, err := ValidateCommand(tc.name, tc.args); err == nil {
			t.Errorf("ValidateCommand(%q, %v) succeeded, want error", tc.name, tc.args)
		}
	}
}

func TestParseVendor(t *testing.T) {
	tests := []struct {
		in   string
		want quicky.VendorType
	}{
		{"", quicky.VendorStandard},
		{"standard", quicky.VendorStandard},
		{"qcy", quicky.VendorStandard},
		{"unknown", quicky.VendorStandard},
		{"JL", quicky.VendorJL},
		{"jl-new", quicky.VendorJLNew},
		{"zr", quicky.VendorZR},
		{"bes", quicky.VendorBES},
		{"wuqi", quicky.VendorWuqi},
	}
	for _, tc := range tests {
		got, err := ParseVendor(tc.in, quicky.VendorStandard)
		if err != nil {
			t.Errorf("ParseVendor(%q): %v", tc.in, err)
			continue
		}
		if got != tc.want {
			t.Errorf("ParseVendor(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
	if _, err := ParseVendor("acme", quicky.VendorStandard); err == nil {
		t.Error("ParseVendor(acme) succeeded, want error")
	}
}

func TestAllRefreshCollapsesDisconnectedErrors(t *testing.T) {
	session := NewSession(0)
	err := session.Execute(allRefresh{})
	if err == nil {
		t.Fatal("Execute(allRefresh) returned nil, want ErrNotConnected")
	}
	if err.Error() != ErrNotConnected.Error() {
		t.Fatalf("Execute(allRefresh) error = %q, want %q", err, ErrNotConnected)
	}
	if !errors.Is(err, ErrNotConnected) {
		t.Fatalf("Execute(allRefresh) error does not wrap ErrNotConnected: %v", err)
	}
}

func TestJoinRefreshErrorsKeepsDistinctFailures(t *testing.T) {
	batteryErr := errors.New("battery read failed")
	versionErr := errors.New("version read failed")

	joined := joinRefreshErrors(batteryErr, versionErr)
	if !errors.Is(joined, batteryErr) || !errors.Is(joined, versionErr) {
		t.Fatalf("joined error lost a cause: %v", joined)
	}
	if !strings.Contains(joined.Error(), batteryErr.Error()) ||
		!strings.Contains(joined.Error(), versionErr.Error()) {
		t.Fatalf("joined error = %q, want both messages", joined)
	}
	if errors.Is(joined, ErrNotConnected) {
		t.Fatalf("joined distinct errors matched ErrNotConnected: %v", joined)
	}

	mixed := joinRefreshErrors(ErrNotConnected, versionErr)
	if mixed.Error() == ErrNotConnected.Error() {
		t.Fatalf("mixed error was collapsed to %q", mixed)
	}
	if !errors.Is(mixed, ErrNotConnected) || !errors.Is(mixed, versionErr) {
		t.Fatalf("mixed error lost a cause: %v", mixed)
	}

	if err := joinRefreshErrors(nil, nil); err != nil {
		t.Fatalf("joinRefreshErrors(nil, nil) = %v, want nil", err)
	}
}
