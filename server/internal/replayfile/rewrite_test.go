package replayfile

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A rewrite by another process holds none of the writer's locks: a line
// written meanwhile must not be lost.
func TestRewriteLeavesAFileThatChangedMeanwhile(t *testing.T) {
	plain := filepath.Join(t.TempDir(), "r.jsonl")
	if err := os.WriteFile(plain, []byte("one\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	err := Rewrite(plain, func(w io.Writer, r io.Reader) (bool, error) {
		if _, err := io.Copy(io.Discard, r); err != nil {
			return false, err
		}
		if err := Append(plain, []byte("two")); err != nil {
			return false, err
		}
		_, err := io.WriteString(w, "ONE\n")
		return true, err
	})
	if !errors.Is(err, ErrChanged) {
		t.Errorf("err = %v, want ErrChanged", err)
	}
	if raw, _ := os.ReadFile(plain); strings.TrimSpace(string(raw)) != "one\ntwo" {
		t.Errorf("the file is %q", raw)
	}
	left, _ := filepath.Glob(plain + ".*")
	if len(left) != 0 {
		t.Errorf("left behind: %v", left)
	}
}
