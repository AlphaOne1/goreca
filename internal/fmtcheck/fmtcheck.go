// SPDX-FileCopyrightText: 2027 The goreca contributors.
// SPDX-License-Identifier: MPL-2.0

// Package fmtcheck checks whether Go files are formatted like "gofmt -s".
//
// golangci-lint only reports formatting problems via its separate "fmt"
// command, and the gofmt binary is not guaranteed to be on the PATH. So the
// check is implemented natively: every file is parsed, imports are sorted,
// the "gofmt -s" simplifications are applied and the file is printed with the
// exact printer configuration gofmt uses (via go/format). If the output
// differs from the input, the file is not formatted.
package fmtcheck

import (
	"bytes"
	"fmt"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"runtime"
	"sync"
)

// Result describes the formatting state of a single file.
type Result struct {
	// File is the path as passed to Check.
	File string
	// Line is the first line that differs from the formatted version
	// (1-based), or 0 if the file is formatted.
	Line int
	// Err is set if the file could not be read or parsed.
	Err error
}

// Formatted reports whether the file is correctly formatted.
func (r Result) Formatted() bool {
	return r.Err == nil && r.Line == 0
}

// Source returns the "gofmt -s" formatted version of src.
func Source(src []byte) ([]byte, error) {
	fset := token.NewFileSet()

	file, err := parser.ParseFile(fset, "", src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil, fmt.Errorf("cannot parse: %w", err)
	}

	// go/format.Node sorts the imports of a complete file, exactly like
	// gofmt does before simplifying.
	simplify(file)

	var buf bytes.Buffer
	if err := format.Node(&buf, fset, file); err != nil {
		return nil, fmt.Errorf("cannot print: %w", err)
	}

	return buf.Bytes(), nil
}

// CheckFile checks a single file.
func CheckFile(path string) Result {
	src, err := os.ReadFile(path) //nolint:gosec // reading the project's files is the purpose
	if err != nil {
		return Result{File: path, Err: err}
	}

	// Line endings are not graded: on Windows, git usually checks out files
	// with CRLF line endings, which would otherwise fail every file.
	src = bytes.ReplaceAll(src, []byte("\r\n"), []byte("\n"))

	res, err := Source(src)
	if err != nil {
		return Result{File: path, Err: fmt.Errorf("cannot format: %w", err)}
	}

	return Result{File: path, Line: firstDiffLine(src, res)}
}

// Check checks all given files concurrently. The results are in the same
// order as paths.
func Check(paths []string) []Result {
	results := make([]Result, len(paths))
	jobs := make(chan int)

	var workers sync.WaitGroup

	for range min(runtime.GOMAXPROCS(0), max(len(paths), 1)) {
		workers.Go(func() {
			for i := range jobs {
				results[i] = CheckFile(paths[i])
			}
		})
	}

	for i := range paths {
		jobs <- i
	}

	close(jobs)
	workers.Wait()

	return results
}

// firstDiffLine returns the 1-based number of the first line in which
// orig and formatted differ, or 0 if they are equal.
func firstDiffLine(orig, formatted []byte) int {
	if bytes.Equal(orig, formatted) {
		return 0
	}

	line := 1

	for i := range min(len(orig), len(formatted)) {
		if orig[i] != formatted[i] {
			return line
		}

		if orig[i] == '\n' {
			line++
		}
	}

	return line
}
