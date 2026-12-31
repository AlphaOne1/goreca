// SPDX-FileCopyrightText: 2027 The goreca contributors.
// SPDX-License-Identifier: MPL-2.0

package report_test

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/AlphaOne1/goreca/grade"
	"github.com/AlphaOne1/goreca/internal/report"
)

const nameGofmt = "gofmt"

func sample() *grade.Result {
	return &grade.Result{
		Checks: []grade.Score{
			{Name: nameGofmt, Weight: 0.3, Percentage: 0.5, FileSummaries: []grade.FileSummary{
				{Filename: "a.go", FileURL: "https://example.com/blob/x/a.go", Errors: []grade.Finding{
					{LineNumber: 3, ErrorString: "file is not gofmt -s formatted", Linter: nameGofmt},
				}},
			}},
			{Name: "go_vet", Weight: 0.3, Percentage: 1},
			{Name: "license", Weight: 0.05, FileSummaries: []grade.FileSummary{
				{FileURL: "https://choosealicense.com/"},
			}},
			{Name: "misspell", Weight: 0, Percentage: 1},
		},
		Average: 0.85,
		Grade:   grade.MarkA,
		Files:   2,
		Issues:  1,
		Level:   grade.LevelClassic,
	}
}

func TestText(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	if err := report.Text(&buf, sample(), true); err != nil {
		t.Fatal(err)
	}

	out := buf.String()
	wants := []string{
		"Grade", "A 85.0%", nameGofmt, "50%", "a.go", "Line 3: file is not gofmt -s formatted", "100% (info)",
	}

	for _, want := range wants {
		if !strings.Contains(out, want) {
			t.Errorf("text report lacks %q:\n%s", want, out)
		}
	}
}

func TestMarkdown(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	if err := report.Markdown(&buf, sample(), "go report", "https://img.example/badge"); err != nil {
		t.Fatal(err)
	}

	out := buf.String()
	for _, want := range []string{
		"# Go Report: A (85.0%)",
		"![go report](https://img.example/badge)",
		"| gofmt | 30% | 50.0% | 1 |",
		"[L3](https://example.com/blob/x/a.go#L3)",
		"No license file found",
		"| misspell | info |",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("markdown report lacks %q:\n%s", want, out)
		}
	}
}

func TestShields(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	if err := report.Shields(&buf, sample(), "go report"); err != nil {
		t.Fatal(err)
	}

	var endpoint map[string]any
	if err := json.Unmarshal(buf.Bytes(), &endpoint); err != nil {
		t.Fatal(err)
	}

	if endpoint["schemaVersion"] != 1.0 || endpoint["message"] != "A" ||
		endpoint["color"] != "green" || endpoint["label"] != "go report" {
		t.Errorf("unexpected endpoint JSON: %v", endpoint)
	}
}

func TestSVG(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	if err := report.SVG(&buf, sample(), `go <report> & co`); err != nil {
		t.Fatal(err)
	}

	dec := xml.NewDecoder(&buf)

	for {
		_, err := dec.Token()
		if err != nil {
			if err.Error() == "EOF" {
				break
			}

			t.Fatalf("badge is not valid XML: %v", err)
		}
	}
}

func TestDefaultLabel(t *testing.T) {
	t.Parallel()

	if report.DefaultLabel(grade.LevelClassic) != "go report" ||
		report.DefaultLabel(grade.LevelHigh) != "go report (high)" {
		t.Error("unexpected default labels")
	}
}

// errWrite is the error of failingWriter.
var errWrite = errors.New("write failed")

// failingWriter fails on every write.
type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errWrite
}

func TestWriteErrors(t *testing.T) {
	t.Parallel()

	res := sample()

	for name, write := range map[string]func() error{
		"text":     func() error { return report.Text(failingWriter{}, res, true) },
		"markdown": func() error { return report.Markdown(failingWriter{}, res, "label", "") },
		"json":     func() error { return report.JSON(failingWriter{}, res) },
		"shields":  func() error { return report.Shields(failingWriter{}, res, "label") },
		"svg":      func() error { return report.SVG(failingWriter{}, res, "label") },
	} {
		if write() == nil {
			t.Errorf("%s: expected write error", name)
		}
	}
}

func TestJSON(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	if err := report.JSON(&buf, sample()); err != nil {
		t.Fatal(err)
	}

	var res grade.Result
	if err := json.Unmarshal(buf.Bytes(), &res); err != nil || res.Grade != grade.MarkA || len(res.Checks) != 4 {
		t.Errorf("JSON does not round-trip (%v): %s", err, buf.String())
	}
}

// golangciSample is a non-classic result with an errored check and many
// findings.
func golangciSample() *grade.Result {
	finding := grade.Finding{LineNumber: 1, ErrorString: "a <b> | c", Linter: "errcheck"}
	files := make([]grade.FileSummary, 0, report.MaxMarkdownFindings+1)

	for i := range report.MaxMarkdownFindings + 1 {
		files = append(files, grade.FileSummary{
			Filename: "f" + strconv.Itoa(i) + ".go",
			Errors:   []grade.Finding{finding},
		})
	}

	return &grade.Result{
		Level:               grade.LevelHigh,
		GolangciLintVersion: "2.16.0",
		Grade:               grade.MarkF,
		Checks: []grade.Score{
			{Name: "golangci-lint", Weight: 0.65, FileSummaries: files},
			{Name: "errcheck", Weight: 0, FileSummaries: files},
			{Name: "license", Weight: 0.05, Error: "cannot read\ndirectory"},
		},
	}
}

func TestGolangciReports(t *testing.T) {
	t.Parallel()

	res := golangciSample()

	var text bytes.Buffer
	if err := report.Text(&text, res, true); err != nil {
		t.Fatal(err)
	}

	if out := text.String(); !strings.Contains(out, "ERROR") || !strings.Contains(out, "(errcheck)") ||
		strings.Count(out, "f0.go") != 1 {
		t.Errorf("unexpected text report:\n%s", out)
	}

	var markdown bytes.Buffer
	if err := report.Markdown(&markdown, res, "label", ""); err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{
		"**error**", "more findings in the JSON report", "a &lt;b&gt; \\| c", "golangci-lint | 2.16.0",
	} {
		if !strings.Contains(markdown.String(), want) {
			t.Errorf("markdown report lacks %q", want)
		}
	}
}

func TestSVGWidth(t *testing.T) {
	t.Parallel()

	var narrow, wide bytes.Buffer
	if err := report.SVG(&narrow, sample(), "iii"); err != nil {
		t.Fatal(err)
	}

	if err := report.SVG(&wide, sample(), "mmm"); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(narrow.String(), `width="`) || narrow.String() == wide.String() {
		t.Error("badge width does not depend on the label")
	}
}
