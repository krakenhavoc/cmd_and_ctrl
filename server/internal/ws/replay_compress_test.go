package ws

import (
	"context"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/replayfile"
)

func compressStack(t *testing.T) (*RoomManager, func(id uuid.UUID, text string, age time.Duration) string, func(plain string) string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "replays"), 0o755); err != nil {
		t.Fatal(err)
	}
	mgr := NewRoomManager(slog.New(slog.NewTextHandler(io.Discard, nil)), dir)
	write := func(id uuid.UUID, text string, age time.Duration) string {
		p := replayPath(dir, id)
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		at := time.Now().Add(-age)
		if err := os.Chtimes(p, at, at); err != nil {
			t.Fatal(err)
		}
		return p
	}
	form := func(plain string) string {
		var out []string
		for _, p := range []string{plain, replayfile.Compressed(plain)} {
			if _, err := os.Stat(p); err == nil {
				out = append(out, strings.TrimPrefix(p, strings.TrimSuffix(plain, ".jsonl")))
			}
		}
		return strings.Join(out, " ")
	}
	return mgr, write, form
}

func readReplay(t *testing.T, plain string) string {
	t.Helper()
	f, err := replayfile.Open(plain)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	raw, err := io.ReadAll(f)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// The sweep takes a replay only when no table can still be writing to it.
func TestCompressReplaysTakesOnlyFinishedQuietTables(t *testing.T) {
	mgr, write, form := compressStack(t)
	live, ended := buildTestGame(t, "L"), buildTestGame(t, "E")
	mgr.Create(live)
	mgr.Create(ended)
	ended.End()

	const text = "{\"seq\":1}\n"
	cases := map[string]struct{ path, want string }{
		"a table that left memory": {write(uuid.New(), text, 2*time.Hour), ".jsonl.zst"},
		"an ended table":           {write(ended.ID, text, 2*time.Hour), ".jsonl.zst"},
		"a table in play":          {write(live.ID, text, 2*time.Hour), ".jsonl"},
		"a replay just written":    {write(uuid.New(), text, time.Minute), ".jsonl"},
	}
	dir := filepath.Join(mgr.DumpDir(), "replays")
	stale, fresh := filepath.Join(dir, "x.jsonl.1.tmp"), filepath.Join(dir, "x.jsonl.2.tmp")
	for _, p := range []string{stale, fresh} {
		if err := os.WriteFile(p, []byte("Alice"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	old := time.Now().Add(-2 * time.Hour)
	if err := os.Chtimes(stale, old, old); err != nil {
		t.Fatal(err)
	}

	mgr.compressReplaysOnce(context.Background(), time.Now())
	for name, c := range cases {
		if got := form(c.path); got != c.want {
			t.Errorf("%s: stored as %q, want %q", name, got, c.want)
		}
		if got := readReplay(t, c.path); got != text {
			t.Errorf("%s: reads %q", name, got)
		}
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Error("a dead process's temporary copy was left behind")
	}
	if _, err := os.Stat(fresh); err != nil {
		t.Error("a temporary file in use was removed")
	}
}

// An ended table can write again (an undo of the last action, a deleted
// account's seat): its earlier lines must still be there.
func TestCommitAfterCompressionKeepsEarlierLines(t *testing.T) {
	mgr, write, form := compressStack(t)
	g := buildTestGame(t, "A")
	r := mgr.Create(g)
	g.End()
	plain := write(g.ID, "{\"seq\":1}\n", 2*time.Hour)
	mgr.compressReplaysOnce(context.Background(), time.Now())
	if got := form(plain); got != ".jsonl.zst" {
		t.Fatalf("stored as %q", got)
	}
	if _, _, err := r.ApplyExternal(func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	if got := form(plain); got != ".jsonl" {
		t.Errorf("stored as %q after a commit", got)
	}
	got := readReplay(t, plain)
	if !strings.HasPrefix(got, "{\"seq\":1}\n") || strings.Count(got, "\n") != 2 {
		t.Errorf("the replay is %d lines starting %.20q, want the old line and a new one", strings.Count(got, "\n"), got)
	}
}

// Account deletion (ADR 0149) and table deletion reach a compressed replay.
func TestCompressedReplayIsScrubbedAndDeleted(t *testing.T) {
	mgr, write, form := compressStack(t)
	id, gone, kept := uuid.New(), uuid.New(), uuid.New()
	line := `{"game":{"seats":[{"id":"` + gone.String() + `","name":"Alice","discord_id":"111"},{"id":"` + kept.String() + `","name":"Bob"}]}}` + "\n"
	plain := write(id, strings.Repeat(line, 50), 2*time.Hour)
	mgr.compressReplaysOnce(context.Background(), time.Now())

	if err := mgr.ScrubPlayerFiles(id, []uuid.UUID{gone}, "Deleted player"); err != nil {
		t.Fatal(err)
	}
	if got := form(plain); got != ".jsonl.zst" {
		t.Errorf("stored as %q after the scrub", got)
	}
	got := readReplay(t, plain)
	if strings.Contains(got, "Alice") || strings.Contains(got, `"111"`) {
		t.Error("the compressed replay still names the deleted person")
	}
	if strings.Count(got, "Deleted player") != 50 || strings.Count(got, "Bob") != 50 {
		t.Error("the scrub lost lines or the other player")
	}

	mgr.Delete(id)
	if got := form(plain); got != "" {
		t.Errorf("deleting the table left %q", got)
	}
}
