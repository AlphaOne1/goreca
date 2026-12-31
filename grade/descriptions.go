// SPDX-FileCopyrightText: The Go Report Card contributors <https://github.com/gojp/goreportcard>
// SPDX-FileCopyrightText: 2027 The goreca contributors.
// SPDX-License-Identifier: Apache-2.0

package grade

// Descriptions of the checks (HTML, as in goreportcard).
const (
	descGofmt = `Gofmt formats Go programs. We check your code like <code>gofmt -s</code>, ` +
		`where <code>-s</code> is for the ` +
		`<a href="https://golang.org/cmd/gofmt/#hdr-The_simplify_command">"simplify" command</a>.`
	descGoVet = "<code>go vet</code> examines Go source code and reports suspicious constructs, " +
		"such as Printf calls whose arguments do not align with the format string."
	descGocyclo = `<a href="https://github.com/fzipp/gocyclo">Gocyclo</a> calculates cyclomatic complexities ` +
		`of functions in Go source code. The cyclomatic complexity of a function is calculated according ` +
		`to the following rules: 1 is the base complexity of a function, +1 for each 'if', 'for', 'case', ` +
		`'&&' or '||'. Go Report Card warns on functions with cyclomatic complexity > 15.`
	descIneffassign = `<a href="https://github.com/gordonklaus/ineffassign">IneffAssign</a> ` +
		`detects ineffectual assignments in Go code.`
	descLicense  = "Checks whether your project has a LICENSE file."
	descMisspell = `<a href="https://github.com/client9/misspell">Misspell</a> Finds commonly misspelled English words`
)
