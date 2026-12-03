package aoctest

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"testing"

	"github.com/justinottesen/aoc-2026/internal/aoc"
)

var samplePattern = regexp.MustCompile(`^input_sample_(\d+)_(\d+)_(.+)\.txt$`)

func Run(t *testing.T, parts ...aoc.Solver) {
	t.Helper()

	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}

	found := false
	for _, e := range entries {
		m := samplePattern.FindStringSubmatch(e.Name())
		if m == nil {
			continue
		}
		found = true
		part, err := strconv.Atoi(m[1])
		if err != nil {
			t.Fatal(err)
		}
		name, expected := e.Name(), m[3]
		t.Run(fmt.Sprintf("part%d/sample%s", part, m[2]), func(t *testing.T) {
			t.Parallel()
			if part < 1 || part > len(parts) {
				t.Skipf("part %d not implemented", part)
			}
			got, err := aoc.Run(name, parts[part-1])
			if err != nil {
				t.Error(err)
			}
			if got != expected {
				t.Errorf("got %q, want %q", got, expected)
			}
		})
	}

	if !found {
		t.Skip("no sample input files found")
	}
}
