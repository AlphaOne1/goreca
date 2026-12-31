// SPDX-FileCopyrightText: 2027 The goreca contributors.
// SPDX-License-Identifier: MPL-2.0

// Package lint runs golangci-lint (v2) and parses its JSON report.
package lint

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Errors returned by the runner.
var (
	// ErrFailed reports that golangci-lint terminated with an error.
	ErrFailed = errors.New("golangci-lint failed")
	// ErrReport reports an error contained in the golangci-lint report.
	ErrReport = errors.New("golangci-lint reported an error")
	// ErrNotFound reports that the golangci-lint executable does not exist.
	ErrNotFound = errors.New("executable not found")
	// ErrVersion reports an unexpected or unsupported golangci-lint version.
	ErrVersion = errors.New("unsupported golangci-lint version")
)

const (
	// exitIssues is the exit code of golangci-lint if issues were found.
	exitIssues = 1
	// stderrLines is the number of lines of golangci-lint's output that are
	// included in error messages.
	stderrLines = 20
	// configPerm is the permission of the temporary configuration file.
	configPerm = 0o600
)

//go:embed configs/*.yaml
var configs embed.FS

// versionRE extracts the version from "golangci-lint --version".
var versionRE = regexp.MustCompile(`version v?(\S+)`)

// Config returns the embedded golangci-lint configuration with the given
// name (e.g. "classic"), or nil if the level runs without a configuration.
func Config(name string) ([]byte, error) {
	if name == "" {
		return nil, nil
	}

	cfg, err := configs.ReadFile("configs/" + name + ".yaml")
	if err != nil {
		return nil, fmt.Errorf("no configuration %q: %w", name, err)
	}

	return cfg, nil
}

// The field names are given by the golangci-lint JSON format.
//
//nolint:tagliatelle // field names defined by golangci-lint
type (
	// Issue is a single finding as reported by golangci-lint.
	Issue struct {
		FromLinter string   `json:"FromLinter"`
		Text       string   `json:"Text"`
		Severity   string   `json:"Severity"`
		Pos        Position `json:"Pos"`
	}

	// Position locates an issue in a file.
	Position struct {
		Filename string `json:"Filename"`
		Line     int    `json:"Line"`
		Column   int    `json:"Column"`
	}

	// Linter is an entry of the report's linter list.
	Linter struct {
		Name    string `json:"Name"`
		Enabled bool   `json:"Enabled"`
	}

	// Warning is a warning of golangci-lint.
	Warning struct {
		Tag  string `json:"Tag"`
		Text string `json:"Text"`
	}

	// Meta is the report section of the golangci-lint output.
	Meta struct {
		Error    string    `json:"Error"`
		Linters  []Linter  `json:"Linters"`
		Warnings []Warning `json:"Warnings"`
	}

	// Report is the parsed golangci-lint JSON output.
	Report struct {
		Issues []Issue `json:"Issues"`
		Report Meta    `json:"Report"`
	}
)

// EnabledLinters returns the names of all linters that were enabled.
func (r *Report) EnabledLinters() []string {
	var names []string

	for _, l := range r.Report.Linters {
		if l.Enabled {
			names = append(names, l.Name)
		}
	}

	return names
}

// ParseReport parses golangci-lint JSON output.
func ParseReport(data []byte) (*Report, error) {
	var rep Report
	if err := json.Unmarshal(data, &rep); err != nil {
		return nil, fmt.Errorf("cannot parse golangci-lint report: %w", err)
	}

	if rep.Report.Error != "" {
		return &rep, fmt.Errorf("%w: %s", ErrReport, rep.Report.Error)
	}

	return &rep, nil
}

// Runner executes golangci-lint.
type Runner struct {
	// Binary is the golangci-lint executable (name or path).
	Binary string
	// Dir is the directory of the module to check.
	Dir string
	// ExtraEnv is appended to the environment of the process.
	ExtraEnv []string
	// Timeout limits the golangci-lint run (0 = no limit).
	Timeout time.Duration
}

// Run runs golangci-lint with the given configuration. A nil config runs
// golangci-lint with its built-in defaults (--no-config); in either case a
// configuration file present in the project is ignored, so that the grade
// does not depend on it.
func (r Runner) Run(ctx context.Context, config []byte) (*Report, error) {
	tmpDir, err := os.MkdirTemp("", "goreca-")
	if err != nil {
		return nil, fmt.Errorf("cannot create temporary directory: %w", err)
	}

	defer func() { _ = os.RemoveAll(tmpDir) }()

	jsonPath := filepath.Join(tmpDir, "report.json")

	args, err := r.args(tmpDir, jsonPath, config)
	if err != nil {
		return nil, err
	}

	output, err := r.exec(ctx, args)
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(jsonPath) //nolint:gosec // our own temporary file
	if err != nil {
		return nil, fmt.Errorf("%w: no report written: %w: %s", ErrFailed, err, output)
	}

	return ParseReport(data)
}

// Version returns the version of the golangci-lint binary, e.g. "2.16.0".
func (r Runner) Version(ctx context.Context) (string, error) {
	if _, err := exec.LookPath(r.binary()); err != nil {
		return "", fmt.Errorf("%w: %s: %w", ErrNotFound, r.binary(), err)
	}

	cmd := exec.CommandContext(ctx, r.binary(), "--version") //nolint:gosec // running golangci-lint is the purpose
	cmd.Env = append(os.Environ(), r.ExtraEnv...)

	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("cannot run %s: %w", r.binary(), err)
	}

	match := versionRE.FindSubmatch(out)
	if match == nil {
		return "", fmt.Errorf("%w: unexpected version output %q", ErrVersion, strings.TrimSpace(string(out)))
	}

	version := string(match[1])
	if !strings.HasPrefix(version, "2.") {
		return version, fmt.Errorf("%w: v2 is required, found %s", ErrVersion, version)
	}

	return version, nil
}

// args builds the command line of golangci-lint.
func (r Runner) args(tmpDir, jsonPath string, config []byte) ([]string, error) {
	args := []string{"run"}

	if config == nil {
		args = append(args, "--no-config")
	} else {
		cfgPath := filepath.Join(tmpDir, ".golangci.yaml")
		if err := os.WriteFile(cfgPath, config, configPerm); err != nil {
			return nil, fmt.Errorf("cannot write configuration: %w", err)
		}

		args = append(args, "--config", cfgPath)
	}

	args = append(args,
		"--path-mode=abs",
		"--output.json.path="+jsonPath,
		"--show-stats=false",
		"--max-issues-per-linter=0",
		"--max-same-issues=0",
		fmt.Sprintf("--issues-exit-code=%d", exitIssues),
	)

	if r.Timeout > 0 {
		args = append(args, "--timeout="+r.Timeout.String())
	}

	return append(args, "./..."), nil
}

// exec runs golangci-lint with the given arguments. It returns the last
// lines of its output for diagnostics.
func (r Runner) exec(ctx context.Context, args []string) (string, error) {
	cmd := exec.CommandContext(ctx, r.binary(), args...) //nolint:gosec // running golangci-lint is the purpose
	cmd.Dir = r.Dir
	cmd.Env = append(os.Environ(), r.ExtraEnv...)

	var output bytes.Buffer

	cmd.Stdout = &output // only the JSON file is of interest
	cmd.Stderr = &output

	runErr := cmd.Run()
	tail := lastLines(output.String(), stderrLines)

	var exitErr *exec.ExitError

	switch {
	case runErr == nil:
		return tail, nil
	case errors.As(runErr, &exitErr) && exitErr.ExitCode() == exitIssues:
		return tail, nil
	case errors.As(runErr, &exitErr):
		return tail, fmt.Errorf("%w (exit code %d): %s", ErrFailed, exitErr.ExitCode(), tail)
	default:
		return tail, fmt.Errorf("%w: cannot start %s: %w", ErrFailed, r.binary(), runErr)
	}
}

func (r Runner) binary() string {
	if r.Binary == "" {
		return "golangci-lint"
	}

	return r.Binary
}

func lastLines(text string, n int) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}

	return strings.Join(lines, "\n")
}
