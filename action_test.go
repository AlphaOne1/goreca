// SPDX-FileCopyrightText: 2027 The goreca contributors.
// SPDX-License-Identifier: MPL-2.0

package main_test

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// actionKeys returns the names of the inputs or outputs (section) declared
// in action.yml.
func actionKeys(t *testing.T, action, section string) []string {
	t.Helper()

	start := strings.Index(action, "\n"+section+":\n")
	if start < 0 {
		t.Fatalf("action.yml has no %s", section)
	}

	body := action[start+len(section)+3:]
	if end := regexp.MustCompile(`(?m)^\S`).FindStringIndex(body); end != nil {
		body = body[:end[0]]
	}

	matches := regexp.MustCompile(`(?m)^  ([a-z-]+):$`).FindAllStringSubmatch(body, -1)
	keys := make([]string, 0, len(matches))

	for _, match := range matches {
		keys = append(keys, match[1])
	}

	return keys
}

// readmeKeys returns the names in the first column of the table below the
// README heading.
func readmeKeys(t *testing.T, readme, heading string) []string {
	t.Helper()

	start := strings.Index(readme, "\n"+heading+"\n")
	if start < 0 {
		t.Fatalf("README.md has no heading %q", heading)
	}

	body := readme[start+len(heading)+2:]
	if end := strings.Index(body, "\n#"); end >= 0 {
		body = body[:end]
	}

	matches := regexp.MustCompile("(?m)^\\| `([a-z-]+)` \\|").FindAllStringSubmatch(body, -1)
	keys := make([]string, 0, len(matches))

	for _, match := range matches {
		keys = append(keys, match[1])
	}

	return keys
}

func TestActionDocumented(t *testing.T) {
	t.Parallel()

	action, err := os.ReadFile("action.yml")
	if err != nil {
		t.Fatal(err)
	}

	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}

	for section, heading := range map[string]string{"inputs": "### Inputs", "outputs": "### Outputs"} {
		declared := actionKeys(t, string(action), section)
		documented := readmeKeys(t, string(readme), heading)

		if len(declared) == 0 || !slices.Equal(declared, documented) {
			t.Errorf("%s of action.yml %v differ from README.md %v", section, declared, documented)
		}
	}
}
