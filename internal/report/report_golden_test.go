// SPDX-FileCopyrightText: 2027 The goreca contributors.
// SPDX-License-Identifier: MPL-2.0

package report_test

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/AlphaOne1/goreca/grade"
	"github.com/AlphaOne1/goreca/internal/report"
)

// updateGolden is the environment variable that rewrites the golden files
// instead of comparing against them:
//
//	GORECA_UPDATE_GOLDEN=1 go test ./internal/report
const updateGolden = "GORECA_UPDATE_GOLDEN"

// stamped sets the fields that differ between real runs to fixed values.
func stamped(res *grade.Result) *grade.Result {
	res.GorecaVersion = "v0.1.0"
	res.GeneratedAt = time.Date(2026, time.December, 24, 18, 30, 0, 0, time.UTC)

	return res
}

// TestGolden compares the complete reports with the files in testdata, so
// that every change of an output format, on which users and the JSON
// compatibility with goreportcard-cli rely, is a deliberate one.
//
// After an intended change of a report, regenerate the golden files and
// review the difference before committing it:
//
//	GORECA_UPDATE_GOLDEN=1 go test ./internal/report
//	git diff internal/report/testdata
//
// A new report or variant gets a new case here; its golden file is created
// the same way. See also CONTRIBUTING.md, "Test your feature".
func TestGolden(t *testing.T) {
	t.Parallel()

	cases := []struct {
		golden string
		res    *grade.Result
		render func(w io.Writer, res *grade.Result) error
	}{
		{"classic.txt", stamped(sample()), func(w io.Writer, res *grade.Result) error {
			return report.Text(w, res, true)
		}},
		{"classic.json", stamped(sample()), report.JSON},
		{"classic.md", stamped(sample()), func(w io.Writer, res *grade.Result) error {
			return report.Markdown(w, res, "go report", "https://example.com/badge.svg")
		}},
		{"classic.svg", stamped(sample()), func(w io.Writer, res *grade.Result) error {
			return report.SVG(w, res, "go report")
		}},
		{"classic-shields.json", stamped(sample()), func(w io.Writer, res *grade.Result) error {
			return report.Shields(w, res, "go report")
		}},
		{"high.txt", stamped(golangciSample()), func(w io.Writer, res *grade.Result) error {
			return report.Text(w, res, false)
		}},
		{"high.md", stamped(golangciSample()), func(w io.Writer, res *grade.Result) error {
			return report.Markdown(w, res, "go report high", "")
		}},
	}

	for _, test := range cases {
		t.Run(test.golden, func(t *testing.T) {
			t.Parallel()

			var buf bytes.Buffer
			if err := test.render(&buf, test.res); err != nil {
				t.Fatal(err)
			}

			testdata, err := os.OpenRoot("testdata")
			if err != nil {
				t.Fatal(err)
			}

			defer func() { _ = testdata.Close() }()

			name := test.golden + ".golden"
			path := filepath.Join("testdata", name)

			if os.Getenv(updateGolden) != "" {
				if err := testdata.WriteFile(name, buf.Bytes(), 0o600); err != nil {
					t.Fatal(err)
				}

				return
			}

			want, err := testdata.ReadFile(name)
			if err != nil {
				t.Fatalf("%v (create it with %s=1)", err, updateGolden)
			}

			if got := buf.Bytes(); !bytes.Equal(got, want) {
				t.Errorf("report differs from %s (update it with %s=1 if intended):\n%s", path, updateGolden, got)
			}
		})
	}
}
