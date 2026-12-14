package suite

import (
	"bufio"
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
// second kind: one line per position that today's heuristic is known to
// miss, so a reader of the report can tell an expected miss from a new
// one and a routine can see what it may pick off.
//
// TestStrengthSuite holds the ledger to the truth both ways: a listed
// position the heuristic now passes is a stale line (delete it in the
// change that fixed it), and a miss that is not listed is an unrecorded
// one (list it, with why, in the change that caused it). Nothing is
// excluded from the pass rate: a known miss counts as a miss.

// KnownMissesFile is the ledger's name inside a suite directory.
const KnownMissesFile = "known-misses.txt"

// KnownMisses reads dir's ledger: position id to the rest of its line
// (the area routine or issue that owns it). A directory without a
// ledger has no known misses. Blank lines and lines starting with '#'
// are skipped.
func KnownMisses(dir string) (map[string]string, error) {
	path := filepath.Join(dir, KnownMissesFile)
	f, err := os.Open(path) //nolint:gosec // the suite reads the directory it was pointed at
	if errors.Is(err, fs.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("suite: %w", err)
	}
	defer func() { _ = f.Close() }()
	out := map[string]string{}
	sc := bufio.NewScanner(f)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		id, rest, _ := strings.Cut(line, " ")
		if _, dup := out[id]; dup {
			return nil, fmt.Errorf("suite: %s:%d: %s is listed twice", path, n, id)
		}
		out[id] = strings.TrimSpace(rest)
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("suite: %s: %w", path, err)
	}
	return out, nil
}
