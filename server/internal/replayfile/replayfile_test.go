package replayfile

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func now(swap func() error) error { return swap() }

func sample(lines int) string {
	var b strings.Builder
	board := strings.Repeat(`{"card":"Forest","tapped":false,"owner":"a"},`, 2000)
	for i := range lines {
		fmt.Fprintf(&b, `{"seq":%d,"board":[%s{}]}`+"\n", i, board)
	}
	return b.String()
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o640); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-3 * time.Hour).Truncate(time.Second)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, plain string) string {
	t.Helper()
	f, err := Open(plain)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	raw, err := io.ReadAll(f)
	if err != nil {
		t.Fatal(err)
	}
	if int64(len(raw)) != f.Size {
		t.Errorf("Size = %d, the replay holds %d bytes", f.Size, len(raw))
	}
	return string(raw)
}

func names(t *testing.T, dir string) string {
	t.Helper()
	es, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range es {
		out = append(out, e.Name())
	}
	return strings.Join(out, " ")
}

func TestCompressThenReadThenExpand(t *testing.T) {
	dir := t.TempDir()
	plain := filepath.Join(dir, "g.jsonl")
	want := sample(120) // about 11 MB, longer than the window
	write(t, plain, want)
	info, _ := os.Stat(plain)

	before, after, err := Compress(plain, now)
	if err != nil {
		t.Fatal(err)
	}
	if before != int64(len(want)) || after == 0 || after*100 > before {
		t.Errorf("compressed %d bytes to %d; repeated lines should shrink a hundredfold", before, after)
	}
	if got := names(t, dir); got != "g.jsonl.zst" {
		t.Errorf("files left: %s", got)
	}
	z, _ := os.Stat(Compressed(plain))
	if !z.ModTime().Equal(info.ModTime()) || z.Mode() != info.Mode() {
		t.Errorf("the compressed file is %v %v, the plain one was %v %v", z.Mode(), z.ModTime(), info.Mode(), info.ModTime())
	}
	if read(t, plain) != want {
		t.Error("the compressed replay does not read back as it was")
	}

	if err := Expand(plain); err != nil {
		t.Fatal(err)
	}
	if raw, _ := os.ReadFile(plain); string(raw) != want {
		t.Error("the expanded replay is not the original")
	}
	if got := names(t, dir); got != "g.jsonl" {
		t.Errorf("files left: %s", got)
	}
}

func TestCompressRefusesAReplayThatChanged(t *testing.T) {
	for name, change := range map[string]func(path string){
		"appended": func(p string) {
			f, _ := os.OpenFile(p, os.O_APPEND|os.O_WRONLY, 0)
			_, _ = f.WriteString("{}\n")
			_ = f.Close()
		},
		"replaced": func(p string) {
			info, _ := os.Stat(p)
			raw, _ := os.ReadFile(p)
			_ = os.WriteFile(p+".new", raw, 0o640)
			_ = os.Chtimes(p+".new", info.ModTime(), info.ModTime())
			_ = os.Rename(p+".new", p)
		},
		"deleted": func(p string) { _ = os.Remove(p) },
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			plain := filepath.Join(dir, "g.jsonl")
			write(t, plain, sample(3))
			_, _, err := Compress(plain, func(swap func() error) error {
				change(plain)
				return swap()
			})
			if !errors.Is(err, ErrChanged) {
				t.Errorf("err = %v, want ErrChanged", err)
			}
			want := "g.jsonl"
			if name == "deleted" {
				want = ""
			}
			if got := names(t, dir); got != want {
				t.Errorf("files left: %q, want %q", got, want)
			}
		})
	}
}

// A crash between publishing one form and removing the other leaves both.
// The plain one may have grown since, so it is the one read.
func TestPlainWinsWhenBothExist(t *testing.T) {
	dir := t.TempDir()
	plain := filepath.Join(dir, "g.jsonl")
	write(t, plain, "{\"seq\":1}\n")
	if _, _, err := Compress(plain, now); err != nil {
		t.Fatal(err)
	}
	longer := "{\"seq\":1}\n{\"seq\":2}\n"
	write(t, plain, longer)
	if got := read(t, plain); got != longer {
		t.Errorf("read %q", got)
	}
	if err := Expand(plain); err != nil {
		t.Fatal(err)
	}
	if raw, _ := os.ReadFile(plain); string(raw) != longer {
		t.Errorf("Expand overwrote the plain file with %q", raw)
	}
	if _, _, err := Compress(plain, now); err != nil {
		t.Fatal(err)
	}
	if got := read(t, plain); got != longer {
		t.Errorf("after compressing again, read %q", got)
	}
}

func TestRewriteKeepsTheForm(t *testing.T) {
	swapName := func(w io.Writer, r io.Reader) (bool, error) {
		raw, err := io.ReadAll(r)
		if err != nil {
			return false, err
		}
		out := bytes.ReplaceAll(raw, []byte("Alice"), []byte("Deleted player"))
		_, err = w.Write(out)
		return !bytes.Equal(out, raw), err
	}
	const text = "{\"name\":\"Alice\"}\n"
	for _, form := range []string{"plain", "compressed", "both"} {
		t.Run(form, func(t *testing.T) {
			dir := t.TempDir()
			plain := filepath.Join(dir, "g.jsonl")
			write(t, plain, text)
			if form != "plain" {
				if _, _, err := Compress(plain, now); err != nil {
					t.Fatal(err)
				}
			}
			if form == "both" {
				write(t, plain, text)
			}
			was := names(t, dir)
			for range 2 { // the second changes nothing
				if err := Rewrite(plain, swapName); err != nil {
					t.Fatal(err)
				}
			}
			if got := names(t, dir); got != was {
				t.Errorf("files are %s, were %s", got, was)
			}
			const want = "{\"name\":\"Deleted player\"}\n"
			if got := read(t, plain); got != want {
				t.Errorf("read %q", got)
			}
			if form == "both" {
				_ = os.Remove(plain)
				if got := read(t, plain); got != want {
					t.Errorf("the compressed copy still reads %q", got)
				}
			}
		})
	}
}

func TestMissingReplay(t *testing.T) {
	plain := filepath.Join(t.TempDir(), "g.jsonl")
	if _, err := Open(plain); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Open: %v", err)
	}
	b, a, err := Compress(plain, now)
	if err != nil || b != 0 || a != 0 {
		t.Errorf("Compress = %d, %d, %v", b, a, err)
	}
	if err := errors.Join(Expand(plain), Remove(plain), Rewrite(plain, nil)); err != nil {
		t.Error(err)
	}
}

func TestTruncatedCompressedReplayIsAnError(t *testing.T) {
	plain := filepath.Join(t.TempDir(), "g.jsonl")
	write(t, plain, sample(3))
	if _, _, err := Compress(plain, now); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(Compressed(plain))
	if err := os.WriteFile(Compressed(plain), raw[:len(raw)/2], 0o640); err != nil {
		t.Fatal(err)
	}
	f, err := Open(plain)
	if err != nil {
		return
	}
	defer func() { _ = f.Close() }()
	if _, err := io.Copy(io.Discard, f); err == nil {
		t.Error("half a compressed replay read to its end")
	}
}
