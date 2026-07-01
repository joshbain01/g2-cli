// Copyright 2026 joshbain01 and contributors. Licensed under Apache-2.0. See LICENSE.
// cli-printing-press: novel-scaffold-test
// Novel command scaffold tests. Keep the wiring smoke test and add behavior cases as needed.

package cli

import (
	"bytes"
	"strings"
	"testing"
)

// TestNovelCategoriesSwitchingMatrixHelpWires smoke-tests that the categories switching-matrix command
// resolves at runtime and renders useful --help output. Catches wiring
// regressions (missing AddCommand, panicking RunE on --help, etc.) before
// review. Keep this smoke test when adding behavior-specific cases.
func TestNovelCategoriesSwitchingMatrixHelpWires(t *testing.T) {
	cmd := RootCmd()
	cmd.SetArgs([]string{"categories", "switching-matrix", "--help"})
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	if err := cmd.Execute(); err != nil {
		t.Fatalf("categories switching-matrix --help error = %v (novel command not wired correctly?)", err)
	}
	help := out.String()
	for _, want := range []string{"Usage:", "switching-matrix"} {
		if !strings.Contains(help, want) {
			t.Fatalf("categories switching-matrix --help missing %q in output:\n%s", want, help)
		}
	}
}
