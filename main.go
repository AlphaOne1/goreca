// SPDX-FileCopyrightText: 2027 The goreca contributors.
// SPDX-License-Identifier: MPL-2.0

// Command goreca grades Go projects like goreportcard did, without a central
// service. It is meant to be run locally or in CI workflows.
//
// Usage:
//
//	goreca [run] [flags] [directory]
//	goreca version [-short]
//	goreca help
//
// Run "goreca -h" for the list of flags.
package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/AlphaOne1/goreca/grade"
	"github.com/AlphaOne1/goreca/internal/report"
	"github.com/AlphaOne1/goreca/internal/version"
)

// Exit codes.
const (
	exitOK        = 0
	exitThreshold = 1
	exitError     = 2
)

const (
	// maxPercent is the highest possible score.
	maxPercent = 100
	// reportPerm is the permission of written report files.
	reportPerm = 0o644
	// defaultTimeout is the default timeout of the golangci-lint run.
	defaultTimeout = 30 * time.Minute
)

// errInvalidFlag is returned for flag values out of range.
var errInvalidFlag = errors.New("invalid flag value")

// errTooManyArgs is returned if more than one directory is given.
var errTooManyArgs = errors.New("too many arguments")

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		switch args[0] {
		case "version":
			return versionCmd(args[1:], stdout, stderr)
		case "help":
			args = []string{"-h"}
		case "run":
			args = args[1:]
		}
	}

	return gradeCmd(args, stdout, stderr)
}

func versionCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("goreca version", flag.ContinueOnError)
	fs.SetOutput(stderr)
	short := fs.Bool("short", false, "print only the version number")

	if err := fs.Parse(args); err != nil {
		return exitError
	}

	out := version.Long()
	if *short {
		out = version.String() + "\n"
	}

	if _, err := io.WriteString(stdout, out); err != nil {
		return exitError
	}

	return exitOK
}

type gradeFlags struct {
	dir       string
	level     string
	jsonFile  string
	mdFile    string
	svgFile   string
	shields   string
	label     string
	badgeURL  string
	urlBase   string
	outputs   string
	golangci  string
	threshold float64
	timeout   time.Duration
	jsonOut   bool
	verbose   bool
}

const usage = `goreca grades Go projects like goreportcard.

Usage:
  goreca [flags] [directory]
  goreca version [-short]

Levels:
  classic  linters and weights of goreportcard (default)
  normal   golangci-lint with its built-in defaults
  high     golangci-lint with a strict configuration
  extreme  golangci-lint with all linters enabled

Exit codes: 0 success, 1 score below threshold, 2 error.

Flags:
`

func parseGradeFlags(args []string, stderr io.Writer) (*gradeFlags, error) {
	opts := &gradeFlags{}
	flags := opts.flagSet(stderr)

	if err := flags.Parse(args); err != nil {
		return nil, fmt.Errorf("invalid arguments: %w", err)
	}

	switch flags.NArg() {
	case 0:
	case 1:
		opts.dir = flags.Arg(0)
	default:
		return nil, fmt.Errorf("%w: %s", errTooManyArgs, strings.Join(flags.Args(), " "))
	}

	return opts, opts.validate()
}

// flagSet defines the flags of the grading command, storing into g.
func (g *gradeFlags) flagSet(stderr io.Writer) *flag.FlagSet {
	opts := g
	flags := flag.NewFlagSet("goreca", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {
		_, _ = io.WriteString(stderr, usage)

		flags.PrintDefaults()
	}

	flags.StringVar(&opts.dir, "d", ".", "root directory of the Go project")
	flags.StringVar(&opts.level, "level", string(grade.LevelClassic), "grading level: "+grade.LevelNames())
	flags.StringVar(&opts.level, "l", string(grade.LevelClassic), "shorthand for -level")
	flags.Float64Var(&opts.threshold, "t", 0, "fail (exit code 1) if the score in percent is below this threshold")
	flags.BoolVar(&opts.jsonOut, "j", false, "write the JSON report to stdout instead of the text report")
	flags.BoolVar(&opts.verbose, "v", false, "list all findings in the text report")
	flags.StringVar(&opts.jsonFile, "o", "", "write the JSON report to this file")
	flags.StringVar(&opts.mdFile, "md", "", "write a Markdown report to this file")
	flags.StringVar(&opts.svgFile, "svg", "", "write an SVG badge to this file")
	flags.StringVar(&opts.shields, "shields", "", "write a shields.io endpoint JSON to this file")
	flags.StringVar(&opts.label, "label", "", `badge label (default "go report", plus the level if not classic)`)
	flags.StringVar(&opts.badgeURL, "badge-url", "", "badge image URL to embed in the Markdown report")
	flags.StringVar(&opts.urlBase, "url-base", "",
		"base URL for links to files, e.g. https://github.com/o/r/blob/<sha>/")
	flags.StringVar(&opts.outputs, "outputs", "",
		"append key=value results (grade, score, ...) to this file, e.g. $GITHUB_OUTPUT")
	flags.StringVar(&opts.golangci, "golangci-lint", envOr("GORECA_GOLANGCI_LINT", "golangci-lint"),
		"golangci-lint v2 executable (env GORECA_GOLANGCI_LINT)")
	flags.DurationVar(&opts.timeout, "timeout", defaultTimeout, "timeout for golangci-lint (0 = none)")

	return flags
}

// validate checks the flag values before the (possibly long) grading starts,
// so that mistakes are reported immediately.
func (g *gradeFlags) validate() error {
	if _, err := grade.ParseLevel(g.level); err != nil {
		return fmt.Errorf("%w: -level %w", errInvalidFlag, err)
	}

	if g.threshold < 0 || g.threshold > maxPercent {
		return fmt.Errorf("%w: -t %g is not between 0 and 100", errInvalidFlag, g.threshold)
	}

	if g.timeout < 0 {
		return fmt.Errorf("%w: -timeout %s is negative", errInvalidFlag, g.timeout)
	}

	for _, output := range []struct{ flag, path string }{
		{"-o", g.jsonFile}, {"-md", g.mdFile}, {"-svg", g.svgFile}, {"-shields", g.shields}, {"-outputs", g.outputs},
	} {
		if err := checkOutputPath(output.flag, output.path); err != nil {
			return err
		}
	}

	return nil
}

// checkOutputPath verifies that a report can be written to path: its
// directory must exist and be writable, and path must not be a directory.
// An empty path is not written at all.
func checkOutputPath(flagName, path string) error {
	if path == "" {
		return nil
	}

	if info, err := os.Stat(path); err == nil && info.IsDir() {
		return fmt.Errorf("%w: %s %q is a directory", errInvalidFlag, flagName, path)
	}

	dir := filepath.Dir(path)
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return fmt.Errorf("%w: %s %q: directory %q does not exist", errInvalidFlag, flagName, path, dir)
	}

	probe, err := os.CreateTemp(dir, ".goreca-probe-*")
	if err != nil {
		return fmt.Errorf("%w: %s %q: directory %q is not writable", errInvalidFlag, flagName, path, dir)
	}

	return errors.Join(probe.Close(), os.Remove(probe.Name()))
}

func (g *gradeFlags) checkOptions(level grade.Level) grade.Options {
	opts := grade.Options{
		Dir:          g.dir,
		Level:        level,
		GolangciLint: g.golangci,
		Timeout:      g.timeout,
		Version:      version.String(),
	}

	if g.urlBase != "" {
		base := g.urlBase
		opts.FileURL = func(rel string) string { return base + rel }
	}

	return opts
}

func gradeCmd(args []string, stdout, stderr io.Writer) int {
	opts, err := parseGradeFlags(args, stderr)
	if errors.Is(err, flag.ErrHelp) {
		return exitOK
	}

	if err != nil {
		logf(stderr, "goreca: %v", err)

		return exitError
	}

	level, _ := grade.ParseLevel(opts.level) // validated with the flags

	if opts.label == "" {
		opts.label = report.DefaultLabel(level)
	}

	// CI systems and service managers stop processes with SIGTERM, an
	// interactive user with SIGINT; both cancel the golangci-lint runs
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	res, err := grade.Run(ctx, opts.checkOptions(level))
	if err != nil {
		logf(stderr, "goreca: %v", err)

		if errors.Is(err, grade.ErrGolangciLintMissing) || errors.Is(err, grade.ErrGolangciLintVersion) {
			logf(stderr, "goreca: set the golangci-lint executable with -golangci-lint or GORECA_GOLANGCI_LINT")
		}

		return exitError
	}

	if opts.jsonOut {
		err = report.JSON(stdout, res)
	} else {
		err = report.Text(stdout, res, opts.verbose)
	}

	if err = errors.Join(err, writeOutputs(opts, res)); err != nil {
		logf(stderr, "goreca: %v", err)

		return exitError
	}

	return verdict(opts, res, stderr)
}

// verdict determines the exit code of a completed grading run.
func verdict(opts *gradeFlags, res *grade.Result, stderr io.Writer) int {
	if res.DidError {
		logf(stderr, "goreca: at least one check failed to run, the grade is not reliable")

		return exitError
	}

	if score := res.Percent(); score < opts.threshold {
		logf(stderr, "goreca: score %.1f%% is below the threshold of %.1f%%", score, opts.threshold)

		return exitThreshold
	}

	return exitOK
}

func writeOutputs(opts *gradeFlags, res *grade.Result) error {
	outputs := []struct {
		render func(w io.Writer) error
		path   string
	}{
		{func(w io.Writer) error { return report.JSON(w, res) }, opts.jsonFile},
		{func(w io.Writer) error { return report.Shields(w, res, opts.label) }, opts.shields},
		{func(w io.Writer) error { return report.SVG(w, res, opts.label) }, opts.svgFile},
		{func(w io.Writer) error { return report.Markdown(w, res, opts.label, opts.badgeURL) }, opts.mdFile},
	}

	for _, output := range outputs {
		if output.path == "" {
			continue
		}

		var buf bytes.Buffer
		if err := output.render(&buf); err != nil {
			return err
		}

		//nolint:gosec // reports are meant to be published
		if err := os.WriteFile(output.path, buf.Bytes(), reportPerm); err != nil {
			return fmt.Errorf("cannot write report: %w", err)
		}
	}

	if opts.outputs == "" {
		return nil
	}

	//nolint:gosec // the path is given by the user, the content is public
	file, err := os.OpenFile(opts.outputs, os.O_APPEND|os.O_CREATE|os.O_WRONLY, reportPerm)
	if err != nil {
		return fmt.Errorf("cannot open outputs file: %w", err)
	}

	_, err = fmt.Fprintf(file, "grade=%s\nscore=%.1f\nfiles=%d\nissues=%d\nlevel=%s\n",
		res.Grade, res.Percent(), res.Files, res.Issues, res.Level)
	if err != nil {
		err = fmt.Errorf("cannot write outputs file: %w", err)
	}

	return errors.Join(err, file.Close())
}

func envOr(key, def string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return def
}

// logf writes a diagnostic line; there is nothing sensible to do if writing
// to stderr fails.
func logf(w io.Writer, format string, args ...any) {
	_, _ = fmt.Fprintf(w, format+"\n", args...)
}
