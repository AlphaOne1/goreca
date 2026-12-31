// SPDX-FileCopyrightText: 2027 The goreca contributors.
// SPDX-License-Identifier: MPL-2.0

// Package grade grades a Go project like Go Report Card did.
//
// Run analyzes a project directory and returns a Result: the grade (A+ to
// F), the score, and per check its percentage, weight and findings. The
// grade is the weighted average of the percentages of the single checks.
// The percentage of a check is the share of graded files without findings
// (for a project with a single file: the share of lines without findings).
//
// The analysis requires golangci-lint v2, which is run as an external
// program; the format check is built in. Rendering the result (text,
// Markdown, badges) is left to the caller, the goreca command is one.
//
//	res, err := grade.Run(ctx, grade.Options{Dir: ".", Level: grade.LevelHigh})
//	if err != nil {
//		return err
//	}
//
//	fmt.Printf("%s (%.1f%%)\n", res.Grade, res.Percent())
package grade

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/AlphaOne1/goreca/internal/files"
	"github.com/AlphaOne1/goreca/internal/fmtcheck"
	"github.com/AlphaOne1/goreca/internal/lint"
	"github.com/AlphaOne1/goreca/internal/version"
)

// Errors returned by Run before the grading starts. They report invalid
// options and missing prerequisites, so the caller can react early.
var (
	// ErrNoGoFiles is returned if the project contains no gradable Go files.
	ErrNoGoFiles = errors.New("no .go files found")
	// ErrInvalidDir is returned if Options.Dir is no readable directory.
	ErrInvalidDir = errors.New("invalid project directory")
	// ErrInvalidOption is returned for invalid option values.
	ErrInvalidOption = errors.New("invalid option")
	// ErrGolangciLintMissing is returned if golangci-lint can not be found.
	ErrGolangciLintMissing = errors.New("golangci-lint is required but was not found")
	// ErrGolangciLintVersion is returned if golangci-lint is not version 2.
	ErrGolangciLintVersion = errors.New("golangci-lint v2 is required")
)

// installHint tells where to get golangci-lint.
const installHint = "install golangci-lint v2, see https://golangci-lint.run/"

// percent converts ratios into percentages.
const percent = 100

// The JSON field names are those of goreportcard-cli, for compatibility.
//
//nolint:tagliatelle // goreportcard compatible JSON
type (
	// Finding is a single finding of a check.
	Finding struct {
		// LineNumber is the line of the finding (0 if unknown).
		LineNumber int `json:"line_number"`
		// Column is the column of the finding (0 if unknown).
		Column int `json:"column,omitempty"`
		// ErrorString is the message of the linter.
		ErrorString string `json:"error_string"`
		// Linter is the name of the reporting linter, e.g. "govet".
		Linter string `json:"linter,omitempty"`
	}

	// FileSummary contains all findings of one check in one file.
	FileSummary struct {
		// Filename is the slash separated path relative to Options.Dir.
		// It is empty for findings concerning the project as a whole
		// (missing license).
		Filename string `json:"filename"`
		// FileURL is the link built by Options.FileURL (or a hint page).
		FileURL string `json:"file_url"`
		// Errors are the findings, sorted by position.
		Errors []Finding `json:"errors"`
	}

	// Score is the result of a single check.
	Score struct {
		// Name of the check, e.g. "gofmt", "go_vet" or "golangci-lint";
		// in the golangci-lint based levels also the single linters.
		Name string `json:"name"`
		// Description of the check (HTML).
		Description string `json:"description"`
		// FileSummaries lists the files with findings, sorted by name.
		FileSummaries []FileSummary `json:"file_summaries"`
		// Weight of the check in the average; 0 for informational checks.
		Weight float64 `json:"weight"`
		// Percentage is the share (0 to 1) of files without findings.
		Percentage float64 `json:"percentage"`
		// Error is set if the check could not run; Percentage is 0 then.
		Error string `json:"error"`
	}

	// Result is the combined result of all checks. The first fields are
	// compatible with the JSON output of goreportcard-cli.
	Result struct {
		// Checks are the single checks, sorted by descending weight.
		Checks []Score `json:"checks"`
		// Average is the weighted average (0 to 1) of the checks.
		Average float64 `json:"average"`
		// Grade is the grade of the average.
		Grade Mark `json:"GradeFromPercentage"`
		// Files is the number of graded files.
		Files int `json:"files"`
		// Issues is the number of files with at least one finding.
		Issues int `json:"issues"`
		// DidError reports whether a check could not run; the grade is not
		// reliable then.
		DidError bool `json:"did_error"`

		// Level is the level the project was graded with.
		Level Level `json:"level"`
		// GorecaVersion is Options.Version.
		GorecaVersion string `json:"goreca_version"`
		// GolangciLintVersion is the version of golangci-lint, e.g. "2.16.0".
		GolangciLintVersion string `json:"golangci_lint_version,omitempty"`
		// EnabledLinters are the linters golangci-lint ran.
		EnabledLinters []string `json:"enabled_linters,omitempty"`
		// GeneratedAt is the time of the grading (UTC).
		GeneratedAt time.Time `json:"generated_at"`
	}
)

// Percent returns the score in percent (0 to 100).
func (r *Result) Percent() float64 {
	return r.Average * percent
}

// Options control a grading run.
type Options struct {
	// FileURL builds a link for a file (slash separated path relative to
	// Dir). May be nil.
	FileURL func(rel string) string
	// Dir is the root directory of the project to grade. It may contain
	// several modules.
	Dir string
	// Level selects the linters and the scoring scheme.
	Level Level
	// Version is the goreca version written into the result. By default
	// it is the version of the goreca module in the running binary.
	Version string
	// GolangciLint is the golangci-lint executable, by default
	// "golangci-lint" (looked up in PATH).
	GolangciLint string
	// Env holds additional environment variables ("KEY=value") for
	// golangci-lint.
	Env []string
	// Timeout limits each golangci-lint run; 0 uses the default of
	// golangci-lint.
	Timeout time.Duration
}

// runner returns the golangci-lint runner configured by the options.
func (o Options) runner() lint.Runner {
	return lint.Runner{Binary: o.GolangciLint, Timeout: o.Timeout, ExtraEnv: o.Env}
}

// lintResult is the outcome of the golangci-lint run.
type lintResult struct {
	report  *lint.Report
	err     error
	version string
}

// Run grades the project in opts.Dir. An empty level means LevelClassic.
//
// Before grading, Run checks the options and the prerequisites and fails
// early: an unknown level is reported as ErrUnknownLevel, a missing project
// directory as ErrInvalidDir, a negative timeout as ErrInvalidOption, a
// missing golangci-lint as ErrGolangciLintMissing and a wrong version of it
// as ErrGolangciLintVersion.
func Run(ctx context.Context, opts Options) (*Result, error) {
	opts, cfg, err := opts.validate()
	if err != nil {
		return nil, err
	}

	set, err := files.Discover(opts.Dir)
	if err != nil {
		return nil, fmt.Errorf("cannot list files: %w", err)
	}

	if len(set.Files) == 0 {
		return nil, fmt.Errorf("%w in %q", ErrNoGoFiles, opts.Dir)
	}

	golangciVersion, err := checkGolangci(ctx, opts.runner())
	if err != nil {
		return nil, err
	}

	grd := grader{opts: opts, set: set}

	// golangci-lint and the format check are independent, run them in
	// parallel.
	fmtDone := make(chan Score, 1)

	go func() { fmtDone <- grd.gofmt() }()

	lres := runLint(ctx, opts, cfg, golangciVersion, set)
	licScore := grd.license()
	fmtScore := <-fmtDone

	res := &Result{
		Files:               len(set.Files),
		Level:               opts.Level,
		GorecaVersion:       opts.Version,
		GolangciLintVersion: lres.version,
		GeneratedAt:         time.Now().UTC(),
		Checks:              []Score{fmtScore, licScore},
	}

	if lres.report != nil {
		res.EnabledLinters = lres.report.EnabledLinters()
	}

	if opts.Level == LevelClassic {
		res.Checks = append(res.Checks, grd.classicScores(lres.report, lres.err)...)
	} else {
		res.Checks = append(res.Checks, grd.golangciScores(lres.report, lres.err)...)
	}

	res.finish()

	return res, nil
}

// runLint runs golangci-lint in every module of the project, as it only
// analyzes the module of its working directory. Without any go.mod it runs
// in the project root.
func runLint(ctx context.Context, opts Options, cfg []byte, version string, set *files.Set) lintResult {
	modules := set.Modules
	if len(modules) == 0 {
		modules = []string{"."}
	}

	var (
		merged *lint.Report
		errs   []error
	)

	for _, module := range modules {
		runner := opts.runner()
		runner.Dir = filepath.Join(set.Root, filepath.FromSlash(module))

		report, err := runner.Run(ctx, cfg)
		if err != nil {
			errs = append(errs, fmt.Errorf("cannot run golangci-lint in module %q: %w", module, err))
		}

		merged = merge(merged, report)
	}

	return lintResult{report: merged, err: errors.Join(errs...), version: version}
}

// config returns the embedded golangci-lint configuration of the level, nil
// if golangci-lint runs without configuration. Only known levels have one.
func (l Level) config() ([]byte, error) {
	cfg, err := lint.Config(l.configName())
	if err != nil {
		return nil, unknownLevel(string(l))
	}

	return cfg, nil
}

// validate checks the options, fills in defaults and returns the
// golangci-lint configuration of the level.
func (o Options) validate() (Options, []byte, error) {
	o.Level = normalize(cmp.Or(string(o.Level), string(LevelClassic)))

	cfg, err := o.Level.config()
	if err != nil {
		return o, nil, err
	}

	if o.Timeout < 0 {
		return o, nil, fmt.Errorf("%w: negative timeout %s", ErrInvalidOption, o.Timeout)
	}

	if o.Version == "" {
		o.Version = version.Module()
	}

	return o, cfg, checkDir(o.Dir)
}

// checkDir verifies that dir is an existing directory.
func checkDir(dir string) error {
	info, err := os.Stat(dir)

	switch {
	case errors.Is(err, fs.ErrNotExist):
		return fmt.Errorf("%w: %q does not exist", ErrInvalidDir, dir)
	case err != nil:
		return fmt.Errorf("%w: %w", ErrInvalidDir, err)
	case !info.IsDir():
		return fmt.Errorf("%w: %q is not a directory", ErrInvalidDir, dir)
	default:
		return nil
	}
}

// checkGolangci verifies that golangci-lint v2 is available and returns its
// version.
func checkGolangci(ctx context.Context, runner lint.Runner) (string, error) {
	version, err := runner.Version(ctx)

	switch {
	case err == nil:
		return version, nil
	case errors.Is(err, lint.ErrNotFound):
		return "", fmt.Errorf("%w: %s; %s", ErrGolangciLintMissing, notFound(runner.Binary), installHint)
	case errors.Is(err, lint.ErrVersion):
		return "", fmt.Errorf("%w: %w; %s", ErrGolangciLintVersion, err, installHint)
	default:
		return "", fmt.Errorf("cannot run golangci-lint: %w", err)
	}
}

// notFound describes why the golangci-lint executable was not found.
func notFound(binary string) string {
	if binary == "" {
		binary = "golangci-lint"
	}

	if strings.ContainsAny(binary, `/\`) {
		return fmt.Sprintf("%q does not exist or is not executable", binary)
	}

	return fmt.Sprintf("%q is not in PATH", binary)
}

// merge adds the issues of report to merged. The linter list is the same
// for all runs, the first one is kept.
func merge(merged, report *lint.Report) *lint.Report {
	if report == nil {
		return merged
	}

	if merged == nil {
		return report
	}

	merged.Issues = append(merged.Issues, report.Issues...)

	return merged
}

// finish computes the average, the grade and the number of affected files.
func (r *Result) finish() {
	slices.SortStableFunc(r.Checks, func(a, b Score) int {
		return cmp.Or(cmp.Compare(b.Weight, a.Weight), cmp.Compare(a.Name, b.Name))
	})

	var total, totalWeight float64

	affected := map[string]bool{}

	for _, score := range r.Checks {
		total += score.Percentage * score.Weight
		totalWeight += score.Weight

		for _, summary := range score.FileSummaries {
			if summary.Filename != "" {
				affected[summary.Filename] = true
			}
		}

		if score.Error != "" {
			r.DidError = true
		}
	}

	if totalWeight > 0 {
		r.Average = total / totalWeight
	}

	r.Issues = len(affected)
	r.Grade = FromPercentage(r.Percent())
}

type grader struct {
	set  *files.Set
	opts Options
}

func (g grader) fileURL(rel string) string {
	if g.opts.FileURL == nil {
		return ""
	}

	return g.opts.FileURL(rel)
}

func (g grader) abs(rel string) string {
	return filepath.Join(g.set.Root, filepath.FromSlash(rel))
}

// percentage computes the passing percentage like goreportcard: the share
// of files without findings, or for a single file the share of lines
// without findings.
func (g grader) percentage(failed []FileSummary) (float64, error) {
	if len(g.set.Files) != 1 {
		return float64(len(g.set.Files)-len(failed)) / float64(len(g.set.Files)), nil
	}

	lines, err := files.LineCount(g.abs(g.set.Files[0]))
	if err != nil {
		return 0, fmt.Errorf("cannot count lines: %w", err)
	}

	lines = max(lines, 1)

	var findings int
	if len(failed) != 0 {
		findings = len(failed[0].Errors)
	}

	return max(float64(lines-findings)/float64(lines), 0), nil
}

func (g grader) score(name, desc string, weight float64, failed []FileSummary, checkErr error) Score {
	score := Score{
		Name:          name,
		Description:   desc,
		Weight:        weight,
		FileSummaries: failed,
	}

	if score.FileSummaries == nil {
		score.FileSummaries = []FileSummary{}
	}

	if checkErr != nil {
		score.Error = checkErr.Error()

		return score
	}

	ratio, err := g.percentage(failed)
	if err != nil {
		score.Error = err.Error()

		return score
	}

	score.Percentage = ratio

	return score
}

func (g grader) gofmt() Score {
	paths := make([]string, len(g.set.Files))
	for i, f := range g.set.Files {
		paths[i] = g.abs(f)
	}

	var failed []FileSummary

	for index, res := range fmtcheck.Check(paths) {
		if res.Formatted() {
			continue
		}

		finding := Finding{LineNumber: res.Line, ErrorString: "file is not gofmt -s formatted", Linter: nameGofmt}
		if res.Err != nil {
			finding = Finding{ErrorString: res.Err.Error(), Linter: nameGofmt}
		}

		rel := g.set.Files[index]
		failed = append(failed, FileSummary{Filename: rel, FileURL: g.fileURL(rel), Errors: []Finding{finding}})
	}

	return g.score(nameGofmt, descGofmt, weightGofmt, failed, nil)
}

func (g grader) license() Score {
	score := Score{
		Name:          nameLicense,
		Description:   descLicense,
		Weight:        weightLicense,
		FileSummaries: []FileSummary{},
	}

	found, err := hasLicense(g.set.Root)

	switch {
	case err != nil:
		score.Error = err.Error()
	case found:
		score.Percentage = 1
	default:
		score.FileSummaries = []FileSummary{{FileURL: "https://choosealicense.com/", Errors: []Finding{}}}
	}

	return score
}

// group distributes the issues of the report over check names. Issues in
// files that are not graded (skipped directories, generated files, files
// outside the project) are dropped.
func (g grader) group(report *lint.Report, checkOf func(linter string) string) map[string][]FileSummary {
	byCheck := map[string]map[string]*FileSummary{}

	for _, issue := range report.Issues {
		name := checkOf(issue.FromLinter)
		if name == "" {
			continue
		}

		rel, ok := g.set.Rel(issue.Pos.Filename)
		if !ok || !g.set.Contains(rel) {
			continue
		}

		if byCheck[name] == nil {
			byCheck[name] = map[string]*FileSummary{}
		}

		summary := byCheck[name][rel]
		if summary == nil {
			summary = &FileSummary{Filename: rel, FileURL: g.fileURL(rel)}
			byCheck[name][rel] = summary
		}

		summary.Errors = append(summary.Errors, Finding{
			LineNumber:  issue.Pos.Line,
			Column:      issue.Pos.Column,
			ErrorString: strings.TrimSpace(issue.Text),
			Linter:      issue.FromLinter,
		})
	}

	out := make(map[string][]FileSummary, len(byCheck))
	for name, summaries := range byCheck {
		out[name] = sortedSummaries(summaries)
	}

	return out
}

// sortedSummaries returns the summaries sorted by file name, with the
// findings of each file sorted by position.
func sortedSummaries(summaries map[string]*FileSummary) []FileSummary {
	list := make([]FileSummary, 0, len(summaries))

	for _, summary := range summaries {
		slices.SortStableFunc(summary.Errors, func(a, b Finding) int {
			return cmp.Or(cmp.Compare(a.LineNumber, b.LineNumber), cmp.Compare(a.Column, b.Column))
		})

		list = append(list, *summary)
	}

	slices.SortFunc(list, func(a, b FileSummary) int { return cmp.Compare(a.Filename, b.Filename) })

	return list
}

func (g grader) classicScores(report *lint.Report, lintErr error) []Score {
	type def struct {
		name, desc string
		weight     float64
	}

	defs := []def{
		{nameGoVet, descGoVet, weightGoVet},
		{nameGocyclo, descGocyclo, weightGocyclo},
		{nameIneffassign, descIneffassign, weightIneffassign},
		{nameMisspell, descMisspell, weightMisspell},
	}

	var grouped map[string][]FileSummary
	if report != nil {
		grouped = g.group(report, classicCheck)
	}

	scores := make([]Score, 0, len(defs))
	for _, d := range defs {
		scores = append(scores, g.score(d.name, d.desc, d.weight, grouped[d.name], lintErr))
	}

	return scores
}

func (g grader) golangciScores(report *lint.Report, lintErr error) []Score {
	if report == nil {
		return []Score{g.score(nameGolangci, descGolangci, weightGolangci, nil, lintErr)}
	}

	all := g.group(report, func(string) string { return nameGolangci })[nameGolangci]
	perLinter := g.group(report, func(l string) string { return l })

	scores := []Score{g.score(nameGolangci, descGolangci, weightGolangci, all, lintErr)}

	for linter, failed := range perLinter {
		scores = append(scores, g.score(linter, fmt.Sprintf(descLinter, linter), 0, failed, nil))
	}

	return scores
}
