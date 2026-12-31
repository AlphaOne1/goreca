// SPDX-FileCopyrightText: 2027 The goreca contributors.
// SPDX-License-Identifier: MPL-2.0

package lint

import "testing"

func TestBinaryDefault(t *testing.T) {
	t.Parallel()

	if got := (Runner{}).binary(); got != "golangci-lint" {
		t.Errorf("binary() = %q", got)
	}
}

func TestLastLines(t *testing.T) {
	t.Parallel()

	if got := lastLines("a\nb\nc\n", 2); got != "b\nc" {
		t.Errorf("lastLines = %q", got)
	}

	if got := lastLines("a", 2); got != "a" {
		t.Errorf("lastLines = %q", got)
	}
}
