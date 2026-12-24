package suite

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// known.go is the strength suite's ledger of known misses (#6572).
//
// The strength suite holds positions the heuristic gets right, which
// guard against regressions, and positions it gets wrong, which are the
// to-do list for the routines that improve it. The ledger names the
// second kind: one file per position that today's heuristic is known to
// miss, so a reader of the report can tell an expected miss from a new
// one and a routine can see what it may pick off.
//
// TestStrengthSuite holds the ledger to the truth both ways: a listed
// position the heuristic now passes is a stale file (delete it in the
// change that fixed it), and a miss that is not listed is an unrecorded
// one (add its file, with why, in the change that caused it). Nothing is
// excluded from the pass rate: a known miss counts as a miss.

// KnownMissesDir is the ledger inside a suite directory: one file per
// position, named `<position id>.txt`, whose text says what the miss is.
// Two branches that each add or delete one merge without a conflict.
const KnownMissesDir = "known-misses"

// movedMissesFile held every known miss, a line each, until #7514. A merge
// that brings it back would hide what it lists, so finding it is an error.
const movedMissesFile = "known-misses.txt"

// KnownMisses reads dir's ledger: position id to what is said of it (the
// area routine or issue that owns it). A directory without a ledger has no
// known misses.
func KnownMisses(dir string) (map[string]string, error) {
	old := filepath.Join(dir, movedMissesFile)
	if _, err := os.Stat(old); err == nil {
		return nil, fmt.Errorf("suite: %s is no longer read: each position has a file in %s/ (scripts/move-known-misses.py moves a branch's edits)", old, KnownMissesDir)
	}
	out := map[string]string{}
	entries, err := os.ReadDir(filepath.Join(dir, KnownMissesDir))
	if errors.Is(err, fs.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, fmt.Errorf("suite: %w", err)
	}
	for _, e := range entries {
		path := filepath.Join(dir, KnownMissesDir, e.Name())
		id, ok := strings.CutSuffix(e.Name(), ".txt")
		if !ok || e.IsDir() {
			if e.Name() == "README.md" {
				continue
			}
			return nil, fmt.Errorf("suite: %s is not a <position id>.txt file", path)
		}
		raw, err := os.ReadFile(path) //nolint:gosec // the suite reads the directory it was pointed at
		if err != nil {
			return nil, fmt.Errorf("suite: %w", err)
		}
		why := strings.Join(strings.Fields(string(raw)), " ")
		if why == "" {
			return nil, fmt.Errorf("suite: %s is empty; say what the miss is", path)
		}
		out[id] = why
	}
	return out, nil
}
