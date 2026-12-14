package util

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

const loginSessionHelperEnv = "INFISICAL_TEST_LOGIN_SESSION_HELPER"
const loginStartedMarker = "login-command-started"

func TestAutomaticLoginDisabled(t *testing.T) {
	tests := []struct {
		value    string
		disabled bool
	}{
		{"", false},
		{"0", false},
		{"false", false},
		{"FALSE", false},
		{" ", false},
		{"1", true},
		{"true", true},
		{"TRUE", true},
		{"yes", true},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%q", tt.value), func(t *testing.T) {
			t.Setenv(INFISICAL_DISABLE_BROWSER_LOGIN_NAME, tt.value)
			if got := AutomaticLoginDisabled(); got != tt.disabled {
				t.Fatalf("AutomaticLoginDisabled() = %v, want %v", got, tt.disabled)
			}
		})
	}
}

// EstablishUserLoginSession exits the process, so each case runs it in a copy of the test binary. The login
// command is replaced by a stub that fails, which keeps the copy from opening a browser or reading a session.
func TestEstablishUserLoginSessionHelper(t *testing.T) {
	if os.Getenv(loginSessionHelperEnv) != "1" {
		t.Skip("helper process for TestEstablishUserLoginSession")
	}

	runLoginCommand = func() error {
		fmt.Fprintln(os.Stdout, loginStartedMarker)
		return errors.New("stubbed login failure")
	}
	EstablishUserLoginSession()
}

func TestEstablishUserLoginSession(t *testing.T) {
	tests := []struct {
		name            string
		env             []string
		wantLoginStart  bool
		wantStderrMatch string
	}{
		{
			name:            "variable unset starts the login",
			wantLoginStart:  true,
			wantStderrMatch: "stubbed login failure",
		},
		{
			name:            "variable set to false starts the login",
			env:             []string{INFISICAL_DISABLE_BROWSER_LOGIN_NAME + "=false"},
			wantLoginStart:  true,
			wantStderrMatch: "stubbed login failure",
		},
		{
			name:            "variable set to true fails without a login",
			env:             []string{INFISICAL_DISABLE_BROWSER_LOGIN_NAME + "=true"},
			wantStderrMatch: "To log in, run [infisical login]",
		},
		{
			name:            "variable set to 1 fails without a login",
			env:             []string{INFISICAL_DISABLE_BROWSER_LOGIN_NAME + "=1"},
			wantStderrMatch: INFISICAL_DISABLE_BROWSER_LOGIN_NAME,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestEstablishUserLoginSessionHelper$")
			cmd.Env = []string{loginSessionHelperEnv + "=1", "HOME=" + t.TempDir()}
			cmd.Env = append(cmd.Env, tt.env...)
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr

			err := cmd.Run()

			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) || exitErr.ExitCode() != 1 {
				t.Fatalf("expected exit code 1, got err=%v stderr=%q", err, stderr.String())
			}
			if started := strings.Contains(stdout.String(), loginStartedMarker); started != tt.wantLoginStart {
				t.Fatalf("login started = %v, want %v (stdout=%q)", started, tt.wantLoginStart, stdout.String())
			}
			if !strings.Contains(stderr.String(), tt.wantStderrMatch) {
				t.Fatalf("stderr %q does not contain %q", stderr.String(), tt.wantStderrMatch)
			}
		})
	}
}
