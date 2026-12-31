// SPDX-FileCopyrightText: 2027 The goreca contributors.
// SPDX-License-Identifier: MPL-2.0

package grade

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// isLicenseName reports whether a (lower case) file name denotes a license
// file. The prefixes are those of goreportcard; a LICENSES directory (REUSE
// layout) matches as well.
func isLicenseName(name string) bool {
	for _, prefix := range []string{"license", "copying", "copyright", "licence", "unlicense", "copyleft"} {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}

	return false
}

// hasLicense reports whether dir contains a license file at its top level.
func hasLicense(dir string) (bool, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false, fmt.Errorf("cannot read project directory: %w", err)
	}

	for _, entry := range entries {
		name := strings.ToLower(entry.Name())

		if filepath.Ext(name) != ".go" && isLicenseName(name) {
			return true, nil
		}
	}

	return false, nil
}
