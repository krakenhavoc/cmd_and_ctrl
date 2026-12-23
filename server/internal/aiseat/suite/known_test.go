package suite

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestKnownMisses(t *testing.T) {
	dir := t.TempDir()
	got, err := KnownMisses(dir)
	if err != nil || len(got) != 0 {
		t.Fatalf("a directory without a ledger: %v, %v", got, err)
	}
	ledger := "# comment\n\nmiss-a targeting: why a\n  miss-b choice: why b  \n"
	if err := os.WriteFile(filepath.Join(dir, KnownMissesFile), []byte(ledger), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err = KnownMisses(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got["miss-a"] != "targeting: why a" || got["miss-b"] != "choice: why b" {
		t.Errorf("parsed %q", got)
	}
	if err := os.WriteFile(filepath.Join(dir, KnownMissesFile), []byte("x one\nx two\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := KnownMisses(dir); err == nil || !strings.Contains(err.Error(), "twice") {
		t.Errorf("a duplicate line: %v", err)
	}
}

// #7514: the newer half of the ledger is one file per position.
func TestKnownMissesReadsOneFilePerPosition(t *testing.T) {
	dir := t.TempDir()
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
	write(KnownMissesFile, "old judged (cast): why\n")
	write(KnownMissesDir+"/README.md", "how to add one")
	write(KnownMissesDir+"/new.txt", "judged (attack): why\n  over two lines\n")
	got, err := KnownMisses(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got["old"] != "judged (cast): why" || got["new"] != "judged (attack): why over two lines" {
		t.Errorf("got %v", got)
	}
	for name, text := range map[string]string{"old.txt": "in both halves", "empty.txt": "\n", "stray.md": "not a miss"} {
		write(KnownMissesDir+"/"+name, text)
		if _, err := KnownMisses(dir); err == nil {
			t.Errorf("%s was accepted", name)
		}
		if err := os.Remove(filepath.Join(dir, KnownMissesDir, name)); err != nil {
			t.Fatal(err)
		}
	}
}
