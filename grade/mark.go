// SPDX-FileCopyrightText: 2027 The goreca contributors.
// SPDX-License-Identifier: MPL-2.0

package grade

// Mark is a grade between A+ (highest) and F (lowest).
type Mark string

// The available grades, identical to goreportcard.
const (
	MarkAPlus Mark = "A+"
	MarkA     Mark = "A"
	MarkB     Mark = "B"
	MarkC     Mark = "C"
	MarkD     Mark = "D"
	MarkE     Mark = "E"
	MarkF     Mark = "F"
)

// Minimum percentages (exclusive) of the grades, as in goreportcard.
const (
	minAPlus = 90
	minA     = 80
	minB     = 70
	minC     = 60
	minD     = 50
	minE     = 40
)

// FromPercentage returns the grade of a percentage (0-100), using the
// thresholds of goreportcard.
func FromPercentage(percentage float64) Mark {
	switch {
	case percentage > minAPlus:
		return MarkAPlus
	case percentage > minA:
		return MarkA
	case percentage > minB:
		return MarkB
	case percentage > minC:
		return MarkC
	case percentage > minD:
		return MarkD
	case percentage > minE:
		return MarkE
	default:
		return MarkF
	}
}
