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

// KnownMissesDir holds the ledger's newer half inside a suite directory: one
// file per position, named `<position id>.txt`, whose text is what the
// ledger line would say (#7514). Add a miss there, not to KnownMissesFile:
// two branches that each add one then merge without a conflict.
const KnownMissesDir = "known-misses"

// KnownMisses reads dir's ledger, both halves: position id to what is said
// of it (the area routine or issue that owns it). A directory without a
// ledger has no known misses. In KnownMissesFile, blank lines and lines
// starting with '#' are skipped. A position listed twice, or in both, is an
// error.
func KnownMisses(dir string) (map[string]string, error) {
	out, err := knownMissesFile(filepath.Join(dir, KnownMissesFile))
	if err != nil {
		return nil, err
	}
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
		if _, dup := out[id]; dup {
			return nil, fmt.Errorf("suite: %s: %s is listed twice", path, id)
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

// knownMissesFile reads the one-line-per-position ledger.
func knownMissesFile(path string) (map[string]string, error) {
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
