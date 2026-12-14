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
