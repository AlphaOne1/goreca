// SPDX-FileCopyrightText: 2027 The goreca contributors.
// SPDX-License-Identifier: MPL-2.0

package grade

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/AlphaOne1/goreca/internal/files"
	"github.com/AlphaOne1/goreca/internal/lint"
)

// The test binary doubles as a fake golangci-lint: if GORECA_FAKE_GOLANGCI
// is set, it answers --version and writes the report given in
// GORECA_FAKE_REPORT (with "ROOT" replaced by the working directory).
func TestMain(m *testing.M) {
	if os.Getenv("GORECA_FAKE_GOLANGCI") != "" {
		os.Exit(fakeGolangci(os.Args[1:]))
	}

	os.Exit(m.Run())
}

func fakeGolangci(args []string) int {
	if len(args) > 0 && args[0] == "--version" {
		return fakeVersion()
	}

	if os.Getenv("GORECA_FAKE_CRASH") != "" {
		return 3 // fails without writing a report
	}

	wd, _ := os.Getwd()
	rep := strings.ReplaceAll(os.Getenv("GORECA_FAKE_REPORT"), "ROOT", filepath.ToSlash(wd))

	for _, arg := range args {
		if path, ok := strings.CutPrefix(arg, "--output.json.path="); ok {
			//nolint:gosec // test helper writing where the code under test asks it to
			if err := os.WriteFile(path, []byte(rep), 0o600); err != nil {
				return 3
			}
		}

		if arg == "--no-config" {
			_, _ = os.Stderr.WriteString("no-config\n")
		}
	}

	if strings.Contains(rep, "FromLinter") {
		return 1
	}

	return 0
}

// fakeVersion answers "golangci-lint --version"; GORECA_FAKE_V1 reports
// version 1, GORECA_FAKE_VERSION_FAIL fails.
func fakeVersion() int {
	switch {
	case os.Getenv("GORECA_FAKE_VERSION_FAIL") != "":
		return 3
	case os.Getenv("GORECA_FAKE_V1") != "":
		_, _ = os.Stdout.WriteString("golangci-lint has version 1.64.8 built with go1.24\n")
	default:
		_, _ = os.Stdout.WriteString("golangci-lint has version 2.16.0 built with go1.27\n")
	}

	return 0
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

const (
	goodFile = "package p\n\nfunc A() int {\n\treturn 1\n}\n"
	badFmt   = "package p\n\nfunc B() int {\n  return 2\n}\n"
)

func fakeExe(t *testing.T) string {
	t.Helper()

	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}

	return exe
}

func fakeEnv(report string) []string {
	return []string{"GORECA_FAKE_GOLANGCI=1", "GORECA_FAKE_REPORT=" + report}
}

func project(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/p\n\ngo 1.24\n")
	writeFile(t, filepath.Join(dir, "a.go"), goodFile)
	writeFile(t, filepath.Join(dir, "b.go"), badFmt)
	writeFile(t, filepath.Join(dir, "sub", "c.go"), goodFile)
	writeFile(t, filepath.Join(dir, "sub", "d.go"), goodFile)
	writeFile(t, filepath.Join(dir, "vendor", "x", "v.go"), badFmt)
	writeFile(t, filepath.Join(dir, "gen.pb.go"), badFmt)

	return dir
}

func approx(t *testing.T, name string, got, want float64) {
	t.Helper()

	if math.Abs(got-want) > 1e-9 {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

func byName(r *Result) map[string]Score {
	scores := map[string]Score{}
	for _, score := range r.Checks {
		scores[score.Name] = score
	}

	return scores
}

func TestRunClassic(t *testing.T) {
	t.Parallel()

	dir := project(t)

	report := `{"Issues":[
		{"FromLinter":"govet","Text":"printf: bad","Pos":{"Filename":"ROOT/sub/c.go","Line":4,"Column":2}},
		{"FromLinter":"govet","Text":"other","Pos":{"Filename":"ROOT/sub/c.go","Line":2,"Column":1}},
		{"FromLinter":"gocyclo","Text":"complex","Pos":{"Filename":"ROOT/a.go","Line":3,"Column":1}},
		{"FromLinter":"govet","Text":"in vendor","Pos":{"Filename":"ROOT/vendor/x/v.go","Line":1,"Column":1}},
		{"FromLinter":"misspell","Text":"typo","Pos":{"Filename":"ROOT/gen.pb.go","Line":1,"Column":1}},
		{"FromLinter":"errcheck","Text":"not classic","Pos":{"Filename":"ROOT/a.go","Line":3,"Column":1}}
	],"Report":{"Linters":[{"Name":"govet","Enabled":true},{"Name":"gocyclo","Enabled":true},{"Name":"bodyclose"}]}}`

	res, err := Run(context.Background(), Options{
		Dir:          dir,
		GolangciLint: fakeExe(t),
		Env:          fakeEnv(report),
		Version:      "test",
	})
	if err != nil {
		t.Fatal(err)
	}

	if res.Files != 4 {
		t.Fatalf("Files = %d, want 4", res.Files)
	}

	scores := byName(res)

	approx(t, nameGofmt, scores[nameGofmt].Percentage, 0.75)
	approx(t, nameGoVet, scores[nameGoVet].Percentage, 0.75)
	approx(t, nameGocyclo, scores[nameGocyclo].Percentage, 0.75)
	approx(t, nameIneffassign, scores[nameIneffassign].Percentage, 1)
	approx(t, nameMisspell, scores[nameMisspell].Percentage, 1) // issue in skipped file
	approx(t, nameLicense, scores[nameLicense].Percentage, 0)

	// (0.75*0.3 + 0.75*0.3 + 0.75*0.1 + 1*0.1 + 0*0.05) / 0.85
	approx(t, "average", res.Average, (0.225+0.225+0.075+0.1)/0.85)

	if res.Grade != MarkB || res.Percent() != res.Average*100 {
		t.Errorf("Grade = %s, want B", res.Grade)
	}

	if res.Issues != 3 {
		t.Errorf("Issues = %d, want 3 (a.go, b.go, sub/c.go)", res.Issues)
	}

	checkClassicDetails(t, res, scores[nameGoVet].FileSummaries)
}

// checkClassicDetails verifies the findings and meta data of TestRunClassic.
func checkClassicDetails(t *testing.T, res *Result, vet []FileSummary) {
	t.Helper()

	if len(vet) != 1 || vet[0].Filename != "sub/c.go" || len(vet[0].Errors) != 2 || vet[0].Errors[0].LineNumber != 2 {
		t.Errorf("unexpected go_vet summaries: %+v", vet)
	}

	if len(res.EnabledLinters) != 2 || res.GolangciLintVersion != "2.16.0" {
		t.Errorf("unexpected meta data: %v %q", res.EnabledLinters, res.GolangciLintVersion)
	}

	if res.Checks[0].Weight < res.Checks[len(res.Checks)-1].Weight {
		t.Error("checks are not sorted by weight")
	}
}

func TestRunNormal(t *testing.T) {
	t.Parallel()

	dir := project(t)
	writeFile(t, filepath.Join(dir, "LICENSE"), "MIT")

	report := `{"Issues":[
		{"FromLinter":"errcheck","Text":"unchecked","Pos":{"Filename":"ROOT/a.go","Line":4,"Column":2}},
		{"FromLinter":"staticcheck","Text":"SA","Pos":{"Filename":"ROOT/a.go","Line":3,"Column":1}},
		{"FromLinter":"staticcheck","Text":"SA","Pos":{"Filename":"ROOT/sub/d.go","Line":3,"Column":1}}
	],"Report":{}}`

	res, err := Run(context.Background(), Options{
		Dir:          dir,
		Level:        LevelNormal,
		GolangciLint: fakeExe(t),
		Env:          fakeEnv(report),
	})
	if err != nil {
		t.Fatal(err)
	}

	scores := byName(res)

	approx(t, nameGolangci, scores[nameGolangci].Percentage, 0.5)
	approx(t, "errcheck", scores["errcheck"].Percentage, 0.75)
	approx(t, "staticcheck", scores["staticcheck"].Percentage, 0.5)
	approx(t, nameLicense, scores[nameLicense].Percentage, 1)

	if scores["errcheck"].Weight != 0 || scores[nameGolangci].Weight != weightGolangci {
		t.Error("unexpected weights")
	}

	approx(t, "average", res.Average, 0.75*0.30+0.5*weightGolangci+0.05)
}

func TestRunLintFailure(t *testing.T) {
	t.Parallel()

	dir := project(t)

	res, err := Run(context.Background(), Options{
		Dir:          dir,
		GolangciLint: fakeExe(t),
		Env:          fakeEnv(`{"Report":{"Error":"boom"}}`),
	})
	if err != nil {
		t.Fatal(err)
	}

	if !res.DidError {
		t.Fatal("DidError not set")
	}

	if vet := byName(res)[nameGoVet]; !strings.Contains(vet.Error, "boom") {
		t.Errorf("go_vet error = %q", vet.Error)
	}
}

func TestRunSingleFile(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a.go"), "package p\n\nvar (\n\tA = 1\n\tB = 2\n)\n\nfunc F() {}\n\nfunc G() {}\n")

	report := `{"Issues":[{"FromLinter":"govet","Text":"x","Pos":{"Filename":"ROOT/a.go","Line":4}}],"Report":{}}`

	res, err := Run(context.Background(), Options{
		Dir:          dir,
		GolangciLint: fakeExe(t),
		Env:          fakeEnv(report),
	})
	if err != nil {
		t.Fatal(err)
	}

	// 10 lines, one finding
	if msg := byName(res)[nameGoVet].Error; msg != "" {
		t.Fatal(msg)
	}

	approx(t, nameGoVet, byName(res)[nameGoVet].Percentage, 0.9)
}

func TestRunNoFiles(t *testing.T) {
	t.Parallel()

	if _, err := Run(context.Background(), Options{Dir: t.TempDir()}); !errors.Is(err, ErrNoGoFiles) {
		t.Fatalf("expected ErrNoGoFiles, got %v", err)
	}
}

func TestRunUnreadableDir(t *testing.T) {
	t.Parallel()

	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("permissions are not enforced")
	}

	dir := project(t)
	locked := filepath.Join(dir, "locked")
	writeFile(t, filepath.Join(locked, "x.go"), goodFile)

	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = os.Chmod(locked, 0o750) }) //nolint:gosec // restores the directory for the cleanup

	if _, err := Run(context.Background(), Options{Dir: dir}); err == nil || !strings.Contains(err.Error(), "list files") {
		t.Errorf("expected an error listing the files, got %v", err)
	}
}

func TestRunLintCrashNormal(t *testing.T) {
	t.Parallel()

	res, err := Run(context.Background(), Options{
		Dir:          project(t),
		Level:        LevelNormal,
		GolangciLint: fakeExe(t),
		Env:          append(fakeEnv(""), "GORECA_FAKE_CRASH=1"),
	})
	if err != nil {
		t.Fatal(err)
	}

	if score := byName(res)[nameGolangci]; !res.DidError || score.Error == "" {
		t.Errorf("expected a failed golangci-lint check, got %+v", score)
	}
}

func TestResultJSONCompat(t *testing.T) {
	t.Parallel()

	data, err := json.Marshal(&Result{Grade: MarkA})
	if err != nil {
		t.Fatal(err)
	}

	keys := []string{`"checks"`, `"average"`, `"GradeFromPercentage":"A"`, `"files"`, `"issues"`, `"did_error"`}

	for _, key := range keys {
		if !strings.Contains(string(data), key) {
			t.Errorf("JSON lacks %s: %s", key, data)
		}
	}
}

func TestFromPercentage(t *testing.T) {
	t.Parallel()

	tests := []struct {
		p    float64
		want Mark
	}{
		{100, MarkAPlus}, {90.1, MarkAPlus}, {90, MarkA}, {80.5, MarkA}, {75, MarkB},
		{65, MarkC}, {55, MarkD}, {45, MarkE}, {40, MarkF}, {0, MarkF},
	}

	for _, tt := range tests {
		if got := FromPercentage(tt.p); got != tt.want {
			t.Errorf("FromPercentage(%v) = %s, want %s", tt.p, got, tt.want)
		}
	}
}

func TestParseLevel(t *testing.T) {
	t.Parallel()

	for _, level := range Levels() {
		got, err := ParseLevel(strings.ToUpper(string(level)))
		if err != nil || got != level {
			t.Errorf("ParseLevel(%q) = %q, %v", level, got, err)
		}
	}

	if _, err := ParseLevel("insane"); err == nil {
		t.Error("expected error for unknown level")
	}
}

func TestEmbeddedConfigs(t *testing.T) {
	t.Parallel()

	for _, level := range Levels() {
		cfg, err := lint.Config(level.configName())
		if err != nil {
			t.Errorf("level %s: %v", level, err)
		}

		if (cfg == nil) != (level == LevelNormal) {
			t.Errorf("level %s: unexpected config presence", level)
		}
	}
}

func TestRunGolangciMissing(t *testing.T) {
	t.Parallel()

	for _, binary := range []string{filepath.Join(t.TempDir(), "does-not-exist"), "surely-no-golangci-lint"} {
		_, err := Run(context.Background(), Options{Dir: project(t), Level: LevelHigh, GolangciLint: binary})
		if !errors.Is(err, ErrGolangciLintMissing) || !strings.Contains(err.Error(), "golangci-lint.run") {
			t.Errorf("%s: expected ErrGolangciLintMissing with install hint, got %v", binary, err)
		}
	}

	if got := notFound(""); got != `"golangci-lint" is not in PATH` {
		t.Errorf("notFound(\"\") = %s", got)
	}
}

func TestRunGolangciUnusable(t *testing.T) {
	t.Parallel()

	tests := []struct {
		env  string
		want error
	}{
		{"GORECA_FAKE_V1=1", ErrGolangciLintVersion},
		{"GORECA_FAKE_VERSION_FAIL=1", nil},
	}

	for _, test := range tests {
		_, err := Run(context.Background(), Options{
			Dir:          project(t),
			GolangciLint: fakeExe(t),
			Env:          append(fakeEnv(""), test.env),
		})

		switch {
		case err == nil:
			t.Errorf("%s: expected an error", test.env)
		case test.want != nil && !errors.Is(err, test.want):
			t.Errorf("%s: expected %v, got %v", test.env, test.want, err)
		}
	}
}

func TestRunInvalidOptions(t *testing.T) {
	t.Parallel()

	file := filepath.Join(t.TempDir(), "file")
	writeFile(t, file, "x")

	tests := []struct {
		opts Options
		want error
	}{
		{Options{Dir: file}, ErrInvalidDir},
		{Options{Dir: filepath.Join(file, "sub")}, ErrInvalidDir},
		{Options{Dir: t.TempDir(), Timeout: -time.Second}, ErrInvalidOption},
	}

	for _, tt := range tests {
		if _, err := Run(context.Background(), tt.opts); !errors.Is(err, tt.want) {
			t.Errorf("%+v: expected %v, got %v", tt.opts, tt.want, err)
		}
	}
}

func TestRunFileURL(t *testing.T) {
	t.Parallel()

	dir := project(t)
	opts := Options{
		Dir:          dir,
		GolangciLint: fakeExe(t), Env: fakeEnv(`{"Report":{}}`),
		FileURL: func(rel string) string { return "https://example.com/" + rel },
	}

	res, err := Run(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}

	fmtFiles := byName(res)[nameGofmt].FileSummaries
	if len(fmtFiles) != 1 || fmtFiles[0].FileURL != "https://example.com/b.go" {
		t.Errorf("unexpected file URL in %+v", fmtFiles)
	}
}

func TestClassicCheck(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"govet": nameGoVet, "typecheck": nameGoVet, nameGocyclo: nameGocyclo,
		nameIneffassign: nameIneffassign, nameMisspell: nameMisspell, "errcheck": "",
	}

	for linter, want := range tests {
		if got := classicCheck(linter); got != want {
			t.Errorf("classicCheck(%q) = %q, want %q", linter, got, want)
		}
	}
}

func TestHasLicenseMissingDir(t *testing.T) {
	t.Parallel()

	if _, err := hasLicense(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Error("expected error for a missing directory")
	}
}

func TestRunModules(t *testing.T) {
	t.Parallel()

	// golangci-lint only analyzes the module of its working directory, so
	// the nested module m must get its own run. The fake reports the issue
	// relative to the module directory: in the root module the file does
	// not exist and the issue is dropped.
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/p\n\ngo 1.24\n")
	writeFile(t, filepath.Join(dir, "a.go"), goodFile)
	writeFile(t, filepath.Join(dir, "m", "go.mod"), "module example.com/p/m\n\ngo 1.24\n")
	writeFile(t, filepath.Join(dir, "m", "bad.go"), goodFile)

	report := `{"Issues":[{"FromLinter":"govet","Text":"bad","Pos":{"Filename":"ROOT/bad.go","Line":3}}]}`

	res, err := Run(context.Background(), Options{
		Dir:          dir,
		GolangciLint: fakeExe(t),
		Env:          fakeEnv(report),
	})
	if err != nil {
		t.Fatal(err)
	}

	vet := byName(res)[nameGoVet]
	if len(vet.FileSummaries) != 1 || vet.FileSummaries[0].Filename != "m/bad.go" {
		t.Fatalf("finding of the nested module missing: %+v", vet.FileSummaries)
	}

	approx(t, nameGoVet, vet.Percentage, 0.5)
}

func TestRunLevelValidation(t *testing.T) {
	t.Parallel()

	if _, err := Run(context.Background(), Options{Dir: t.TempDir(), Level: "bogus"}); !errors.Is(err, ErrUnknownLevel) {
		t.Errorf("expected ErrUnknownLevel, got %v", err)
	}

	res, err := Run(context.Background(), Options{
		Dir:          project(t),
		Level:        " HIGH ",
		GolangciLint: fakeExe(t),
		Env:          fakeEnv(`{"Report":{}}`),
	})
	if err != nil || res.Level != LevelHigh {
		t.Errorf("level not normalized: %v %v", res, err)
	}
}

func TestRunMissingDir(t *testing.T) {
	t.Parallel()

	if _, err := Run(context.Background(), Options{Dir: filepath.Join(t.TempDir(), "missing")}); err == nil {
		t.Error("expected error for a missing directory")
	}
}

func TestRunModulesLintCrash(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/p\n\ngo 1.24\n")
	writeFile(t, filepath.Join(dir, "a.go"), goodFile)
	writeFile(t, filepath.Join(dir, "m", "go.mod"), "module example.com/p/m\n\ngo 1.24\n")
	writeFile(t, filepath.Join(dir, "m", "b.go"), goodFile)

	res, err := Run(context.Background(), Options{
		Dir:          dir,
		GolangciLint: fakeExe(t),
		Env:          append(fakeEnv(""), "GORECA_FAKE_CRASH=1"),
	})
	if err != nil {
		t.Fatal(err)
	}

	vet := byName(res)[nameGoVet]
	if !res.DidError || !strings.Contains(vet.Error, `module "."`) || !strings.Contains(vet.Error, `module "m"`) {
		t.Errorf("expected errors of both modules, got %q", vet.Error)
	}
}

func TestRunUnparsableFile(t *testing.T) {
	t.Parallel()

	dir := project(t)
	writeFile(t, filepath.Join(dir, "broken.go"), "package p\n\nfunc {\n")

	res, err := Run(context.Background(), Options{Dir: dir, GolangciLint: fakeExe(t), Env: fakeEnv(`{"Report":{}}`)})
	if err != nil {
		t.Fatal(err)
	}

	for _, summary := range byName(res)[nameGofmt].FileSummaries {
		if summary.Filename == "broken.go" {
			if finding := summary.Errors[0]; finding.LineNumber != 0 || !strings.Contains(finding.ErrorString, "format") {
				t.Errorf("unexpected finding %+v", finding)
			}

			return
		}
	}

	t.Error("unparsable file not reported by the format check")
}

func TestGraderFileErrors(t *testing.T) {
	t.Parallel()

	// a single graded file that vanished and a root that can not be read
	missing := filepath.Join(t.TempDir(), "missing")
	grd := grader{set: &files.Set{Root: missing, Files: []string{"gone.go"}}}

	if score := grd.score(nameGoVet, descGoVet, weightGoVet, nil, nil); score.Error == "" {
		t.Error("expected an error counting the lines of a vanished file")
	}

	if score := grd.license(); score.Error == "" {
		t.Error("expected an error reading a missing root")
	}
}
