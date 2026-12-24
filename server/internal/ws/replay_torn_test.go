package ws

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/replayfile"
)

// tornLine is what a full disk or a killed process leaves of an append.
const tornLine = `{"seq":2,"game":{"seats":[{"name":"Ali`

// replayFrames counts the frames a reader gets to, and reports whether it
// reached the end of the file.
func replayFrames(t *testing.T, plain string) (n int, whole bool) {
	t.Helper()
	f, err := replayfile.Open(plain)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	dec := json.NewDecoder(f)
	for {
		var p protocol.SnapshotPayload
		if err := dec.Decode(&p); err != nil {
			return n, errors.Is(err, io.EOF)
		}
		n++
	}
}

// A line cut short must cost that line, not every line written after it:
// readers stop at the first one they cannot decode.
func TestCommitAfterATornReplayLineStaysReadable(t *testing.T) {
	for _, compressed := range []bool{false, true} {
		mgr, write, form := compressStack(t)
		g := buildTestGame(t, "A")
		r := mgr.Create(g)
		plain := write(g.ID, "{\"seq\":1}\n"+tornLine, 2*time.Hour)
		if compressed {
			g.End()
			mgr.compressReplaysOnce(context.Background(), time.Now())
			if got := form(plain); got != ".jsonl.zst" {
				t.Fatalf("stored as %q", got)
			}
		}
		for range 3 {
			if _, _, err := r.ApplyExternal(func() error { return nil }); err != nil {
				t.Fatal(err)
			}
		}
		if n, whole := replayFrames(t, plain); n != 4 || !whole {
			t.Errorf("compressed %v: a reader gets %d frames (whole %v), want the first and the 3 after the torn one", compressed, n, whole)
		}
	}
}

// Account deletion (ADR 0149) reaches a replay with an unreadable line, at
// its end or, from before appends repaired it, in the middle.
func TestScrubReachesAReplayWithATornLine(t *testing.T) {
	gone := uuid.New()
	line := `{"game":{"seats":[{"id":"` + gone.String() + `","name":"Alice"}]}}` + "\n"
	for name, text := range map[string]string{
		"at the end":    line + line + tornLine,
		"in the middle": line + tornLine + line + line,
	} {
		for _, compressed := range []bool{false, true} {
			mgr, write, _ := compressStack(t)
			id := uuid.New()
			plain := write(id, text, 2*time.Hour)
			if compressed {
				mgr.compressReplaysOnce(context.Background(), time.Now())
			}
			if err := mgr.ScrubPlayerFiles(id, []uuid.UUID{gone}, "Deleted player"); err != nil {
				t.Errorf("%s, compressed %v: %v", name, compressed, err)
			}
			if got := readReplay(t, plain); strings.Contains(got, "Ali") {
				t.Errorf("%s, compressed %v: the replay still names the deleted person", name, compressed)
			}
			if n, whole := replayFrames(t, plain); n != 2 || !whole {
				t.Errorf("%s, compressed %v: %d frames (whole %v), want 2", name, compressed, n, whole)
			}
		}
	}
}
