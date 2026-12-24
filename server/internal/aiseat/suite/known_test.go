package suite

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// #7514: the ledger is one file per position.
func TestKnownMisses(t *testing.T) {
	dir := t.TempDir()
	got, err := KnownMisses(dir)
	if err != nil || len(got) != 0 {
		t.Fatalf("a directory without a ledger: %v, %v", got, err)
	}
	write := func(name, text string) {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(KnownMissesDir+"/README.md", "how to add one")
	write(KnownMissesDir+"/a.txt", "judged (cast): why\n")
	write(KnownMissesDir+"/b.txt", "judged (attack): why\n  over two lines\n")
	got, err = KnownMisses(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got["a"] != "judged (cast): why" || got["b"] != "judged (attack): why over two lines" {
		t.Errorf("got %v", got)
	}
	for name, text := range map[string]string{
		KnownMissesDir + "/empty.txt": "\n",
		KnownMissesDir + "/stray.md":  "not a miss",
		movedMissesFile:               "a judged (cast): why\n",
	} {
		write(name, text)
		if _, err := KnownMisses(dir); err == nil || !strings.Contains(err.Error(), filepath.Base(name)) {
			t.Errorf("%s: got error %v", name, err)
		}
		if err := os.Remove(filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
}
