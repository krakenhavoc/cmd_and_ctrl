package suite

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestStrengthPositionsAreReadOnce keeps every test here on loadStrength.
// One Load(strengthDir) costs about 3 GB of allocation and 50 s under
// -race; two extra ones ran CI's server-test (rest) out of memory.
func TestStrengthPositionsAreReadOnce(t *testing.T) {
	files, err := filepath.Glob("*_test.go")
	if err != nil {
		t.Fatal(err)
	}
	const call = "= Load(" + "strengthDir)"
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if n := strings.Count(string(b), call); n > 0 && f != "strength_test.go" {
			t.Errorf("%s reads the whole strength directory %d time(s): use loadStrength(t), or LoadFile(p.path) for a board it edits", f, n)
		}
	}
}
