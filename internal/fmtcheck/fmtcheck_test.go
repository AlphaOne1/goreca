// SPDX-FileCopyrightText: 2027 The goreca contributors.
// SPDX-License-Identifier: MPL-2.0

package fmtcheck_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/AlphaOne1/goreca/internal/fmtcheck"
)

// Names of test cases that real gofmt judges differently on purpose.
const (
	caseSyntaxError = "syntax-error"
	caseCRLF        = "crlf"
)

type testCase struct {
	name, src string
	line      int
	formatted bool
}

func testCases() []testCase {
	return []testCase{
		{"formatted", "package p\n\nfunc F() {}\n", 0, true},
		{"indent", "package p\n\nfunc F() {\n  return\n}\n", 4, false},
		{"imports", "package p\n\nimport (\n\t\"os\"\n\t\"fmt\"\n)\n\nvar _, _ = fmt.Println, os.Exit\n", 4, false},
		{"composite", "package p\n\nvar x = []T{T{1}, T{2}}\n\ntype T struct{ a int }\n", 3, false},
		{"pointer-composite", "package p\n\nvar x = []*T{&T{1}}\n\ntype T struct{ a int }\n", 3, false},
		{"map-composite", "package p\n\nvar x = map[string]T{\"a\": T{1}}\n\ntype T struct{ a int }\n", 3, false},
		{"slice-len", "package p\n\nfunc F(s []int) []int { return s[1:len(s)] }\n", 3, false},
		{"slice-len-other", "package p\n\nfunc F(s, t []int) []int { return s[1:len(t)] }\n", 0, true},
		{"range-blank", "package p\n\nfunc F(s []int) {\n\tfor i, _ := range s {\n\t\t_ = i\n\t}\n}\n", 4, false},
		{"range-only-blank", "package p\n\nfunc F(s []int) {\n\tfor _ = range s {\n\t}\n}\n", 4, false},
		{"empty-decl", "package p\n\nconst ()\n\nfunc F() {}\n", 3, false},
		{"empty-decl-comment", "package p\n\nconst ( /* keep */ )\n\nfunc F() {}\n", 0, true},
		{"nested-slice", "package p\n\nvar x = [][]int{[]int{1}}\n", 3, false},
		{"anonymous-struct", "package p\n\nvar x = []struct{ a int }{struct{ a int }{1}}\n", 3, false},
		{"array-length", "package p\n\nvar x = [][2]int{[2]int{1, 2}}\n", 3, false},
		{"array-length-differs", "package p\n\nvar x = [][2]int{[3]int{1, 2, 3}}\n", 0, true},
		{"type-differs", "package p\n\nvar x = [][]int{[]string{\"a\"}}\n", 0, true},
		{"selector", "package p\n\nvar x = []a.T{a.T{}}\n", 3, false},
		{"call-length", "package p\n\nvar x = [][f(n)]int{[f(n)]int{}}\n", 3, false},
		{"call-ellipsis", "package p\n\nvar x = [][f(n)]int{[f(n...)]int{}}\n", 0, true},
		{"pointer-differs", "package p\n\nvar x = []*T{&U{}}\n", 0, true},
		{"pointer-variable", "package p\n\nvar x = []*T{&v, -w}\n", 0, true},
		{"slice-3-index", "package p\n\nfunc F(s []int) []int { return s[1:len(s):len(s)] }\n", 0, true},
		{"slice-selector", "package p\n\nfunc F(s S) []int { return s.f[1:len(s.f)] }\n", 0, true},
		{"slice-cap", "package p\n\nfunc F(s []int) []int { return s[1:cap(s)] }\n", 0, true},
		{"slice-variable", "package p\n\nfunc F(s []int, n int) []int { return s[1:n] }\n", 0, true},
		{caseCRLF, "package p\r\n\r\nfunc F() {}\r\n", 0, true},
		{caseSyntaxError, "package p\n\nfunc {\n", 0, false},
	}
}

func TestCheckFile(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	for _, test := range testCases() {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			path := filepath.Join(dir, test.name+".go")
			if err := os.WriteFile(path, []byte(test.src), 0o600); err != nil {
				t.Fatal(err)
			}

			res := fmtcheck.CheckFile(path)
			if res.Formatted() != test.formatted {
				t.Fatalf("Formatted() = %v, want %v (err %v)", res.Formatted(), test.formatted, res.Err)
			}

			if test.name == caseSyntaxError && res.Err == nil {
				t.Fatal("expected parse error")
			}

			if res.Line != test.line {
				t.Errorf("Line = %d, want %d", res.Line, test.line)
			}
		})
	}
}

// TestAgainstGofmt compares the results with the real "gofmt -s -l", if it
// is available.
func TestAgainstGofmt(t *testing.T) {
	t.Parallel()

	gofmt, err := exec.LookPath("gofmt")
	if err != nil {
		t.Skip("gofmt not found")
	}

	dir := t.TempDir()

	var paths []string

	for _, test := range testCases() {
		if test.name == caseSyntaxError || test.name == caseCRLF {
			continue
		}

		path := filepath.Join(dir, test.name+".go")
		if err := os.WriteFile(path, []byte(test.src), 0o600); err != nil {
			t.Fatal(err)
		}

		paths = append(paths, path)
	}

	for _, res := range fmtcheck.Check(paths) {
		//nolint:gosec // test against the real gofmt
		out, err := exec.CommandContext(t.Context(), gofmt, "-s", "-l", res.File).Output()
		if err != nil {
			t.Fatalf("gofmt %s: %v", res.File, err)
		}

		if gofmtOK := len(out) == 0; gofmtOK != res.Formatted() {
			t.Errorf("%s: gofmt says formatted=%v, fmtcheck says %v",
				filepath.Base(res.File), gofmtOK, res.Formatted())
		}
	}
}

func TestCheckOrderAndMissing(t *testing.T) {
	t.Parallel()

	res := fmtcheck.Check([]string{"does-not-exist.go"})
	if len(res) != 1 || res[0].Err == nil || res[0].Formatted() {
		t.Fatalf("unexpected result %+v", res)
	}

	if len(fmtcheck.Check(nil)) != 0 {
		t.Fatal("expected no results")
	}
}

// FuzzSource checks that arbitrary input never makes the format check panic
// and that formatted output is stable.
func FuzzSource(f *testing.F) {
	for _, test := range testCases() {
		f.Add([]byte(test.src))
	}

	f.Fuzz(func(t *testing.T, src []byte) {
		formatted, err := fmtcheck.Source(src)
		if err != nil {
			return
		}

		again, err := fmtcheck.Source(formatted)
		if err != nil {
			t.Fatalf("formatted output does not parse: %v\n%s", err, formatted)
		}

		if !bytes.Equal(formatted, again) {
			t.Errorf("formatting is not stable:\n%s\n---\n%s", formatted, again)
		}
	})
}
