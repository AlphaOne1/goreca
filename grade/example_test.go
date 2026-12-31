// SPDX-FileCopyrightText: 2027 The goreca contributors.
// SPDX-License-Identifier: MPL-2.0

package grade_test

import (
	"context"
	"fmt"
	"log"

	"github.com/AlphaOne1/goreca/grade"
)

// Grading a project requires golangci-lint v2 in PATH (or set
// Options.GolangciLint). This example is compiled, but not run.
//
//nolint:testableexamples // needs golangci-lint and a project, no fixed output
func ExampleRun() {
	res, err := grade.Run(context.Background(), grade.Options{
		Dir:   ".",
		Level: grade.LevelClassic,
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("grade %s, score %.1f%%, %d of %d files with findings\n",
		res.Grade, res.Percent(), res.Issues, res.Files)

	for _, check := range res.Checks {
		if check.Error != "" {
			fmt.Printf("%s failed to run: %s\n", check.Name, check.Error)

			continue
		}

		for _, file := range check.FileSummaries {
			for _, finding := range file.Errors {
				fmt.Printf("%s:%d: %s (%s)\n", file.Filename, finding.LineNumber, finding.ErrorString, check.Name)
			}
		}
	}
}

func ExampleFromPercentage() {
	fmt.Println(grade.FromPercentage(85))
	fmt.Println(grade.FromPercentage(90) == grade.MarkA)
	// Output:
	// A
	// true
}
