// SPDX-FileCopyrightText: 2027 The goreca contributors.
// SPDX-License-Identifier: MPL-2.0

package lint_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/AlphaOne1/goreca/internal/lint"
)

// Environment variables controlling the fake golangci-lint.
const (
	envFake   = "GORECA_FAKE_GOLANGCI"
	envMode   = "GORECA_FAKE_MODE"
	envArgs   = "GORECA_FAKE_ARGS"
	envReport = "GORECA_FAKE_REPORT"
)

// The test binary doubles as a fake golangci-lint if envFake is set.
func TestMain(m *testing.M) {
	if os.Getenv(envFake) != "" {
		os.Exit(fakeGolangci(os.Args[1:]))
	}

	os.Exit(m.Run())
}

// fakeGolangci emulates golangci-lint. The mode selects the behavior:
// "fail" exits with code 3, "noreport" writes no report, "v1" reports
// version 1, "garbage" prints an unparsable version.
func fakeGolangci(args []string) int {
	mode := os.Getenv(envMode)

	if len(args) > 0 && args[0] == "--version" {
		fakeVersion(mode)

		return 0
	}

	return fakeRun(args, mode)
}

// fakeVersion prints the version output of the fake golangci-lint.
func fakeVersion(mode string) {
	switch mode {
	case "v1":
		_, _ = os.Stdout.WriteString("golangci-lint has version 1.64.8 built with go1.24\n")
	case "garbage":
		_, _ = os.Stdout.WriteString("something else\n")
	default:
		_, _ = os.Stdout.WriteString("golangci-lint has version v2.16.0 built with go1.27\n")
	}
}

// fakeRun emulates "golangci-lint run", recording the arguments if asked to.
func fakeRun(args []string, mode string) int {
	if path := os.Getenv(envArgs); path != "" {
		//nolint:gosec // test helper writing where the test asks it to
		_ = os.WriteFile(filepath.Clean(path), []byte(strings.Join(args, "\n")), 0o600)
	}

	switch mode {
	case "fail":
		_, _ = os.Stderr.WriteString("level=error msg=\"boom\"\n")

		return 3
	case "noreport":
		return 0
	}

	for _, arg := range args {
		if path, ok := strings.CutPrefix(arg, "--output.json.path="); ok {
			//nolint:gosec // test helper writing where the code under test asks it to
			if err := os.WriteFile(filepath.Clean(path), []byte(os.Getenv(envReport)), 0o600); err != nil {
				return 4
			}
		}
	}

	return 1
}

func fakeRunner(t *testing.T, mode, report string) (lint.Runner, string) {
	t.Helper()

	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}

	argsFile := filepath.Join(t.TempDir(), "args")

	return lint.Runner{
		Binary: exe,
		Dir:    t.TempDir(),
		ExtraEnv: []string{
			envFake + "=1", envMode + "=" + mode, envArgs + "=" + argsFile, envReport + "=" + report,
		},
	}, argsFile
}

func readArgs(t *testing.T, path string) []string {
	t.Helper()

	data, err := os.ReadFile(path) //nolint:gosec // test file
	if err != nil {
		t.Fatal(err)
	}

	return strings.Split(string(data), "\n")
}

func TestRunWithoutConfig(t *testing.T) {
	t.Parallel()

	runner, argsFile := fakeRunner(t, "", `{"Issues":[{"FromLinter":"govet","Pos":{"Line":1}}]}`)

	rep, err := runner.Run(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}

	if len(rep.Issues) != 1 {
		t.Errorf("issues = %v", rep.Issues)
	}

	args := readArgs(t, argsFile)
	if args[0] != "run" || !slices.Contains(args, "--no-config") || args[len(args)-1] != "./..." {
		t.Errorf("unexpected arguments %v", args)
	}

	if slices.ContainsFunc(args, func(a string) bool { return strings.HasPrefix(a, "--timeout") }) {
		t.Error("no timeout expected")
	}
}

func TestRunWithConfig(t *testing.T) {
	t.Parallel()

	runner, argsFile := fakeRunner(t, "", `{}`)
	runner.Timeout = time.Minute

	if _, err := runner.Run(t.Context(), []byte("version: \"2\"\n")); err != nil {
		t.Fatal(err)
	}

	args := readArgs(t, argsFile)
	if !slices.Contains(args, "--config") || !slices.Contains(args, "--timeout=1m0s") {
		t.Errorf("unexpected arguments %v", args)
	}
}

func TestRunFailures(t *testing.T) {
	t.Parallel()

	for _, mode := range []string{"fail", "noreport"} {
		runner, _ := fakeRunner(t, mode, "")

		if _, err := runner.Run(t.Context(), nil); !errors.Is(err, lint.ErrFailed) {
			t.Errorf("mode %s: expected ErrFailed, got %v", mode, err)
		}
	}

	runner, _ := fakeRunner(t, "", "")
	runner.Binary = filepath.Join(t.TempDir(), "does-not-exist")

	if _, err := runner.Run(t.Context(), nil); !errors.Is(err, lint.ErrFailed) {
		t.Errorf("missing binary: expected ErrFailed, got %v", err)
	}

	if _, err := runner.Version(t.Context()); err == nil {
		t.Error("missing binary: expected version error")
	}
}

func TestVersion(t *testing.T) {
	t.Parallel()

	tests := []struct {
		mode, want string
		wantErr    bool
	}{
		{mode: "", want: "2.16.0"},
		{mode: "v1", want: "1.64.8", wantErr: true},
		{mode: "garbage", wantErr: true},
	}

	for _, test := range tests {
		runner, _ := fakeRunner(t, test.mode, "")

		got, err := runner.Version(t.Context())
		if got != test.want || (err != nil) != test.wantErr {
			t.Errorf("mode %q: Version() = %q, %v", test.mode, got, err)
		}

		if test.wantErr && !errors.Is(err, lint.ErrVersion) {
			t.Errorf("mode %q: expected ErrVersion, got %v", test.mode, err)
		}
	}
}

func TestConfigUnknown(t *testing.T) {
	t.Parallel()

	if _, err := lint.Config("insane"); err == nil {
		t.Error("expected error for an unknown configuration")
	}
}

func TestVersionNotFound(t *testing.T) {
	t.Parallel()

	runner := lint.Runner{Binary: filepath.Join(t.TempDir(), "missing")}
	if _, err := runner.Version(t.Context()); !errors.Is(err, lint.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}
