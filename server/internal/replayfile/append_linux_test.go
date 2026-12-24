package replayfile

import (
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestAppendCutsATornLine(t *testing.T) {
	long := strings.Repeat("x", 200<<10) // more than one read back from the end
	for name, c := range map[string]struct{ before, want string }{
		"no file yet":       {"", "new\n"},
		"whole lines":       {"a\nb\n", "a\nb\nnew\n"},
		"a short fragment":  {"a\nb", "a\nnew\n"},
		"a long fragment":   {"a\n" + long, "a\nnew\n"},
		"only a fragment":   {long, "new\n"},
		"a long whole line": {long + "\n", long + "\nnew\n"},
	} {
		p := filepath.Join(t.TempDir(), "r.jsonl")
		if c.before != "" {
			if err := os.WriteFile(p, []byte(c.before), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if err := Append(p, []byte("new")); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got, _ := os.ReadFile(p); string(got) != c.want {
			t.Errorf("%s: %d bytes, want %d", name, len(got), len(c.want))
		}
	}
}

// A file size limit stops a write part way, as a full disk does.
func TestFailedAppendLeavesNoFragment(t *testing.T) {
	p := filepath.Join(t.TempDir(), "r.jsonl")
	if err := Append(p, []byte("a")); err != nil {
		t.Fatal(err)
	}
	signal.Ignore(syscall.SIGXFSZ)
	defer signal.Reset(syscall.SIGXFSZ)
	var was syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_FSIZE, &was); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &syscall.Rlimit{Cur: 1000, Max: was.Max}); err != nil {
		t.Skip("cannot limit the file size:", err)
	}
	err := Append(p, []byte(strings.Repeat("b", 5000)))
	if rerr := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &was); rerr != nil {
		t.Fatal(rerr)
	}
	if err == nil {
		t.Fatal("the append past the limit succeeded")
	}
	if got, _ := os.ReadFile(p); string(got) != "a\n" {
		t.Errorf("the failed append left %d bytes, want the 2 before it", len(got))
	}
}
