// SPDX-FileCopyrightText: 2027 The goreca contributors.
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// Files in the graded project controlling the fake golangci-lint, which runs
// in the project directory. goreca ignores them, as they are no Go files.
const (
	fakeReportFile = "fake-report.json"
	fakeFailFile   = "fake-fail"
)

// The test binary doubles as a fake golangci-lint when it is called like
// golangci-lint ("--version" or "run" instead of the -test.* flags).
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "run") {
		os.Exit(fakeGolangci(os.Args[1:]))
	}

	os.Exit(m.Run())
}

func fakeGolangci(args []string) int {
	if args[0] == "--version" {
		_, _ = os.Stdout.WriteString("golangci-lint has version 2.16.0 built with go1.27\n")

		return 0
	}

	if _, err := os.Stat(fakeFailFile); err == nil {
		return 3
	}

	report, err := os.ReadFile(fakeReportFile)
	if err != nil {
		return 4
	}

	wd, _ := os.Getwd()
	report = bytes.ReplaceAll(report, []byte("ROOT"), []byte(filepath.ToSlash(wd)))

	for _, arg := range args {
		if path, ok := strings.CutPrefix(arg, "--output.json.path="); ok {
			if err := writeReport(path, report); err != nil {
				return 4
			}
		}
	}

	return 1
}

// writeReport writes the report to the file goreca asked for, confined to
// the directory of that file.
func writeReport(path string, report []byte) error {
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return fmt.Errorf("cannot open report directory: %w", err)
	}

	defer func() { _ = root.Close() }()

	file, err := root.Create(filepath.Base(path))
	if err != nil {
		return fmt.Errorf("cannot create report: %w", err)
	}

	_, err = file.Write(report)

	return errors.Join(err, file.Close())
}

// fixture creates a project with three files, one of them with a go vet
// finding, and prepares the fake golangci-lint. It returns the project
// directory and the arguments selecting the fake.
func fixture(t *testing.T, fail bool) (string, []string) {
	t.Helper()

	dir := t.TempDir()
	files := map[string]string{
		"go.mod":       "module example.com/p\n\ngo 1.24\n",
		"LICENSE":      "MIT\n",
		"a.go":         "package p\n\nfunc A() {}\n",
		"b.go":         "package p\n\nfunc B() {}\n",
		"c.go":         "package p\n\nfunc C() {}\n",
		fakeReportFile: `{"Issues":[{"FromLinter":"govet","Text":"bad","Pos":{"Filename":"ROOT/a.go","Line":3}}]}`,
	}

	if fail {
		files[fakeFailFile] = ""
	}

	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}

	return dir, []string{"-golangci-lint", exe}
}

func TestVersionCommand(t *testing.T) {
	t.Parallel()

	const cmd = "version"

	var out, errOut bytes.Buffer

	if code := run([]string{cmd}, &out, &errOut); code != exitOK {
		t.Fatalf("exit code %d: %s", code, errOut.String())
	}

	if !strings.HasPrefix(out.String(), "goreca ") {
		t.Errorf("unexpected output %q", out.String())
	}

	out.Reset()

	code := run([]string{cmd, "-short"}, &out, &errOut)
	if code != exitOK || strings.Contains(out.String(), "goreca") {
		t.Errorf("unexpected short output %q (code %d)", out.String(), code)
	}

	if code := run([]string{cmd, "-nosuchflag"}, &out, &errOut); code != exitError {
		t.Errorf("bad version flag: exit code %d", code)
	}
}

func TestBadArguments(t *testing.T) {
	t.Parallel()

	for _, args := range [][]string{
		{"-level", "insane"},
		{"-nosuchflag"},
		{"a", "b"},
		{t.TempDir()}, // no Go files
	} {
		var out, errOut bytes.Buffer
		if code := run(args, &out, &errOut); code != exitError {
			t.Errorf("%v: exit code %d, want %d", args, code, exitError)
		}
	}
}

func TestHelp(t *testing.T) {
	t.Parallel()

	var out, errOut bytes.Buffer

	if code := run([]string{"help"}, &out, &errOut); code != exitOK {
		t.Fatalf("exit code %d", code)
	}

	if !strings.Contains(errOut.String(), "extreme") {
		t.Errorf("help lacks levels: %s", errOut.String())
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()

	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		t.Fatal(err)
	}

	return string(data)
}

func TestGradeWithOutputs(t *testing.T) {
	t.Parallel()

	dir, args := fixture(t, false)
	out := t.TempDir()

	path := func(name string) string { return filepath.Join(out, name) }

	args = append([]string{"run"}, args...)
	args = append(args,
		"-o", path("r.json"), "-md", path("r.md"), "-svg", path("r.svg"), "-shields", path("b.json"),
		"-outputs", path("outputs"), "-url-base", "https://example.com/blob/x/", "-label", "my label",
		dir)

	var stdout, stderr bytes.Buffer

	if code := run(args, &stdout, &stderr); code != exitOK {
		t.Fatalf("exit code %d: %s", code, stderr.String())
	}

	if !strings.Contains(stdout.String(), "Grade") {
		t.Errorf("text report missing: %s", stdout.String())
	}

	if outputs := readFile(t, path("outputs")); !strings.Contains(outputs, "grade=A\nscore=88.2") ||
		!strings.Contains(outputs, "level=classic") {
		t.Errorf("unexpected outputs %q", outputs)
	}

	if md := readFile(t, path("r.md")); !strings.Contains(md, "https://example.com/blob/x/a.go#L3") {
		t.Errorf("markdown report lacks file link:\n%s", md)
	}

	if badge := readFile(t, path("b.json")); !strings.Contains(badge, "my label") {
		t.Errorf("badge lacks label: %s", badge)
	}

	for _, name := range []string{"r.json", "r.svg"} {
		if readFile(t, path(name)) == "" {
			t.Errorf("%s is empty", name)
		}
	}
}

func TestGradeJSONAndThreshold(t *testing.T) {
	t.Parallel()

	dir, args := fixture(t, false)

	var stdout, stderr bytes.Buffer

	code := run(append(args, "-j", "-t", "99", dir), &stdout, &stderr)
	if code != exitThreshold {
		t.Fatalf("exit code %d, want %d: %s", code, exitThreshold, stderr.String())
	}

	var res struct {
		Grade string `json:"GradeFromPercentage"` //nolint:tagliatelle // goreportcard compatible JSON
	}

	if err := json.Unmarshal(stdout.Bytes(), &res); err != nil || res.Grade == "" {
		t.Errorf("invalid JSON report (%v): %s", err, stdout.String())
	}
}

func TestGradeLintFailure(t *testing.T) {
	t.Parallel()

	dir, args := fixture(t, true)

	var stdout, stderr bytes.Buffer

	if code := run(append(args, dir), &stdout, &stderr); code != exitError {
		t.Fatalf("exit code %d, want %d", code, exitError)
	}

	if !strings.Contains(stderr.String(), "not reliable") {
		t.Errorf("unexpected stderr: %s", stderr.String())
	}
}

func TestGradeUnwritableOutput(t *testing.T) {
	t.Parallel()

	dir, args := fixture(t, false)
	missing := filepath.Join(t.TempDir(), "missing", "r.json")

	for _, flagName := range []string{"-o", "-outputs"} {
		var stdout, stderr bytes.Buffer

		if code := run(append(args, flagName, missing, dir), &stdout, &stderr); code != exitError {
			t.Errorf("%s: exit code %d, want %d", flagName, code, exitError)
		}
	}
}

func TestEnvOr(t *testing.T) {
	t.Parallel()

	if got := envOr("GORECA_SURELY_UNSET_VARIABLE", "fallback"); got != "fallback" {
		t.Errorf("envOr = %q", got)
	}

	if got := envOr("PATH", "fallback"); got == "fallback" {
		t.Error("envOr ignored a set variable")
	}
}

func TestInvalidFlags(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	for _, args := range [][]string{
		{"-l", "insane"},
		{"-t", "101"},
		{"-t", "-1"},
		{"-timeout", "-1s"},
		{"-o", filepath.Join(dir, "missing", "r.json")},
		{"-md", dir},
	} {
		var stdout, stderr bytes.Buffer

		if code := run(append(args, dir), &stdout, &stderr); code != exitError || stdout.Len() != 0 {
			t.Errorf("%v: exit code %d, output %q", args, code, stdout.String())
		}

		if !strings.HasPrefix(stderr.String(), "goreca: ") {
			t.Errorf("%v: unexpected message %q", args, stderr.String())
		}
	}
}

func TestGolangciMissing(t *testing.T) {
	t.Parallel()

	dir, _ := fixture(t, false)

	var stdout, stderr bytes.Buffer

	code := run([]string{"-golangci-lint", filepath.Join(t.TempDir(), "nope"), dir}, &stdout, &stderr)
	if code != exitError || !strings.Contains(stderr.String(), "golangci-lint is required") ||
		!strings.Contains(stderr.String(), "-golangci-lint or GORECA_GOLANGCI_LINT") {
		t.Errorf("exit code %d, unexpected message %q", code, stderr.String())
	}
}

func TestUnwritableOutputs(t *testing.T) {
	t.Parallel()

	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("permissions are not enforced")
	}

	dir, args := fixture(t, false)
	out := t.TempDir()
	readOnly := filepath.Join(out, "read-only")

	if err := os.WriteFile(readOnly, nil, 0o400); err != nil {
		t.Fatal(err)
	}

	locked := filepath.Join(out, "locked")
	if err := os.Mkdir(locked, 0o500); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		flag, path, want string
	}{
		{"-o", filepath.Join(locked, "r.json"), "not writable"}, // detected before grading
		{"-o", readOnly, "cannot write report"},                 // detected when writing
		{"-outputs", readOnly, "cannot open outputs file"},
	}

	for _, test := range tests {
		var stdout, stderr bytes.Buffer

		code := run(append(args, test.flag, test.path, dir), &stdout, &stderr)
		if code != exitError || !strings.Contains(stderr.String(), test.want) {
			t.Errorf("%s %s: exit code %d, message %q", test.flag, test.path, code, stderr.String())
		}
	}
}

func TestManpagesDocumentFlags(t *testing.T) {
	t.Parallel()

	pages, err := filepath.Glob(filepath.Join("man", "*.1.tmpl"))
	if err != nil || len(pages) == 0 {
		t.Fatalf("no manual pages found: %v", err)
	}

	flags := (&gradeFlags{}).flagSet(io.Discard)

	for _, page := range pages {
		text := readFile(t, page)

		flags.VisitAll(func(f *flag.Flag) {
			// troff escapes the minus signs of option names
			if name := `\-` + strings.ReplaceAll(f.Name, "-", `\-`); !strings.Contains(text, name) {
				t.Errorf("%s does not document the flag -%s", page, f.Name)
			}
		})

		if !strings.Contains(text, "GORECA_GOLANGCI_LINT") || !strings.Contains(text, "version") {
			t.Errorf("%s lacks the environment or the version command", page)
		}
	}
}
