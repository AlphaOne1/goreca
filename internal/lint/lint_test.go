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

	"github.com/AlphaOne1/goreca/internal/lint"
)

func TestParseReport(t *testing.T) {
	t.Parallel()

	data := []byte(`{
		"Issues": [{"FromLinter":"govet","Text":"bad","Severity":"","SourceLines":["x"],
		            "Pos":{"Filename":"/p/a.go","Offset":10,"Line":3,"Column":2},"ExpectNoLint":false}],
		"Report": {"Linters":[{"Name":"govet","Enabled":true},{"Name":"bodyclose"},{"Name":"errcheck","Enabled":true}],
		           "Warnings":[{"Tag":"config","Text":"warn"}]}
	}`)

	rep, err := lint.ParseReport(data)
	if err != nil {
		t.Fatal(err)
	}

	if len(rep.Issues) != 1 || rep.Issues[0].Pos.Line != 3 || rep.Issues[0].FromLinter != "govet" {
		t.Errorf("unexpected issues: %+v", rep.Issues)
	}

	if got := rep.EnabledLinters(); !slices.Equal(got, []string{"govet", "errcheck"}) {
		t.Errorf("EnabledLinters = %v", got)
	}
}

func TestParseReportError(t *testing.T) {
	t.Parallel()

	_, err := lint.ParseReport([]byte(`{"Report":{"Error":"no go files"}}`))
	if !errors.Is(err, lint.ErrReport) || !strings.Contains(err.Error(), "no go files") {
		t.Errorf("expected report error, got %v", err)
	}

	if _, err := lint.ParseReport([]byte(`not json`)); err == nil {
		t.Error("expected parse error")
	}
}

func TestConfigs(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"classic", "high", "extreme"} {
		cfg, err := lint.Config(name)
		if err != nil || !strings.Contains(string(cfg), `version: "2"`) {
			t.Errorf("config %s: %v", name, err)
		}
	}

	if cfg, err := lint.Config(""); cfg != nil || err != nil {
		t.Error("empty name must yield no config")
	}
}

// FuzzParseReport checks that arbitrary golangci-lint output never makes the
// parser panic.
func FuzzParseReport(f *testing.F) {
	f.Add([]byte(`{"Issues":[{"FromLinter":"govet","Pos":{"Filename":"a.go","Line":1}}],"Report":{}}`))
	f.Add([]byte(`{"Report":{"Error":"boom","Linters":[{"Name":"govet","Enabled":true}]}}`))
	f.Add([]byte(`not json`))

	f.Fuzz(func(t *testing.T, data []byte) {
		rep, err := lint.ParseReport(data)
		if err == nil && rep == nil {
			t.Fatal("no report and no error")
		}

		if rep != nil {
			_ = rep.EnabledLinters()
		}
	})
}

// TestRepositoryConfig ensures that the golangci-lint configuration of the
// repository applies the same standard as the level "high".
func TestRepositoryConfig(t *testing.T) {
	t.Parallel()

	high, err := lint.Config("high")
	if err != nil {
		t.Fatal(err)
	}

	repo, err := os.ReadFile(filepath.Join("..", "..", ".golangci.yaml"))
	if err != nil {
		t.Fatal(err)
	}

	if string(repo) != string(high) {
		t.Error(".golangci.yaml differs from the configuration of the level high")
	}
}
