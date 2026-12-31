// SPDX-FileCopyrightText: 2027 The goreca contributors.
// SPDX-License-Identifier: MPL-2.0

package grade

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Level selects how strictly a project is graded.
type Level string

// The available levels.
const (
	// LevelClassic grades exactly like goreportcard.
	LevelClassic Level = "classic"
	// LevelNormal runs golangci-lint with its built-in defaults.
	LevelNormal Level = "normal"
	// LevelHigh runs golangci-lint with a strict configuration.
	LevelHigh Level = "high"
	// LevelExtreme runs golangci-lint with all linters enabled.
	LevelExtreme Level = "extreme"
)

// ErrUnknownLevel is returned by ParseLevel for an unknown level name.
var ErrUnknownLevel = errors.New("unknown level")

// Levels returns all levels in increasing strictness.
func Levels() []Level {
	return []Level{LevelClassic, LevelNormal, LevelHigh, LevelExtreme}
}

// ParseLevel parses a level name (case-insensitive).
func ParseLevel(name string) (Level, error) {
	level := normalize(name)
	if slices.Contains(Levels(), level) {
		return level, nil
	}

	return "", unknownLevel(name)
}

// normalize converts a level name to its canonical form.
func normalize(name string) Level {
	return Level(strings.ToLower(strings.TrimSpace(name)))
}

// unknownLevel returns the error for an unknown level name.
func unknownLevel(name string) error {
	return fmt.Errorf("%w %q (valid: %s)", ErrUnknownLevel, name, LevelNames())
}

// LevelNames returns the level names, separated by commas.
func LevelNames() string {
	levels := Levels()
	names := make([]string, len(levels))

	for i, l := range levels {
		names[i] = string(l)
	}

	return strings.Join(names, ", ")
}

// configName returns the name of the embedded golangci-lint configuration,
// or "" if golangci-lint runs without configuration.
func (l Level) configName() string {
	if l == LevelNormal {
		return ""
	}

	return string(l)
}

// Names of the checks.
const (
	nameGofmt       = "gofmt"
	nameGoVet       = "go_vet"
	nameGocyclo     = "gocyclo"
	nameIneffassign = "ineffassign"
	nameLicense     = "license"
	nameMisspell    = "misspell"
	nameGolangci    = "golangci-lint"
)

// Weights of the checks. The classic values are those of goreportcard
// (golint, staticcheck and errcheck are disabled there, too).
const (
	weightGofmt       = 0.30
	weightGoVet       = 0.30
	weightGocyclo     = 0.10
	weightIneffassign = 0.10
	weightLicense     = 0.05
	weightMisspell    = 0.0

	// weightGolangci is the weight of the combined golangci-lint check in
	// the non-classic levels: everything except gofmt and license.
	weightGolangci = 1 - weightGofmt - weightLicense
)

// Descriptions of the golangci-lint checks (HTML).
const (
	descGolangci = `<a href="https://golangci-lint.run/">golangci-lint</a> with the linters of the selected ` +
		`level. The percentage is the share of files without any finding.`
	descLinter = "Findings of the golangci-lint linter %s " +
		"(informational, already contained in the golangci-lint check)."
)

// classicCheck maps a golangci-lint linter name to the classic check it
// counts for, or "" if the linter is not part of the classic checks. Type
// check errors count for go vet, which fails on them as well.
func classicCheck(linter string) string {
	switch linter {
	case "govet", "typecheck":
		return nameGoVet
	case nameGocyclo, nameIneffassign, nameMisspell:
		return linter
	default:
		return ""
	}
}
