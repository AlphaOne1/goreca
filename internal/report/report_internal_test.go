// SPDX-FileCopyrightText: 2027 The goreca contributors.
// SPDX-License-Identifier: MPL-2.0

package report

import (
	"testing"

	"github.com/AlphaOne1/goreca/grade"
)

func TestColors(t *testing.T) {
	t.Parallel()

	marks := []grade.Mark{
		grade.MarkAPlus, grade.MarkA, grade.MarkB, grade.MarkC, grade.MarkD, grade.MarkE, grade.MarkF, "?",
	}
	colors := map[string]bool{}
	hexColors := map[string]bool{}

	for _, mark := range marks {
		colors[color(mark)] = true
		hexColors[hexColor(mark)] = true
	}

	// A+ to D have own colors, E and F share red, unknown grades are grey
	if len(colors) != 7 || len(hexColors) != 7 {
		t.Errorf("unexpected colors %v %v", colors, hexColors)
	}

	if color(grade.MarkF) != "red" || hexColor("?") != "#9f9f9f" {
		t.Error("unexpected color assignment")
	}
}
