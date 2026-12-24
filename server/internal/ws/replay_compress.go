package ws

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/replayfile"
)

const (
	// replayQuiet is how long a replay must have been still before it is
	// compressed. It outlasts a deploy, during which the outgoing process
	// may still be writing to files the new one can see.
	replayQuiet = time.Hour
	// replaySweepEvery is how often finished replays are looked for.
	replaySweepEvery = time.Hour
)

// CompressReplays compresses finished replays (#7511) until ctx ends: once a
// replayQuiet after start, then every replaySweepEvery. Run it on its own
// goroutine.
func (m *RoomManager) CompressReplays(ctx context.Context) {
	t := time.NewTimer(replayQuiet)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			m.compressReplaysOnce(ctx, time.Now())
			t.Reset(replaySweepEvery)
		}
	}
}

// compressReplaysOnce compresses, one at a time, every plain replay that
// has been still for replayQuiet and whose table is over or no longer in
// memory. A table that starts writing again gets its plain file back
// (appendReplayLocked).
func (m *RoomManager) compressReplaysOnce(ctx context.Context, now time.Time) {
	dir := m.DumpDir()
	if dir == "" {
		return
	}
	entries, err := os.ReadDir(filepath.Join(dir, "replays"))
	if err != nil {
		if !os.IsNotExist(err) {
			m.log.Warn("replay compression: list failed", "err", err)
		}
		return
	}
	var files int
	var before, after int64
	for _, e := range entries {
		if ctx.Err() != nil {
			return
		}
		// A process that died mid-rewrite left a copy no deletion reaches.
		if strings.HasSuffix(e.Name(), ".tmp") {
			if info, err := e.Info(); err == nil && now.Sub(info.ModTime()) >= replayQuiet {
				_ = os.Remove(filepath.Join(dir, "replays", e.Name()))
			}
			continue
		}
		name, ok := strings.CutSuffix(e.Name(), ".jsonl")
		if !ok {
			continue
		}
		id, err := uuid.Parse(name)
		if err != nil {
			continue
		}
		info, err := e.Info()
		if err != nil || now.Sub(info.ModTime()) < replayQuiet {
			continue
		}
		if r := m.Get(id); r != nil && r.Game.CurrentState() != game.StateEnded {
			continue
		}
		b, a, err := replayfile.Compress(replayPath(dir, id), func(swap func() error) error {
			// The order ScrubPlayerFiles takes them in.
			if r := m.Get(id); r != nil {
				r.mu.Lock()
				defer r.mu.Unlock()
			}
			m.replayMu.Lock()
			defer m.replayMu.Unlock()
			return swap()
		})
		if errors.Is(err, replayfile.ErrChanged) {
			continue // written to, scrubbed or deleted meanwhile
		}
		if err != nil {
			m.log.Warn("replay compression failed", "game_id", id, "err", err)
			continue
		}
		if b > 0 {
			files++
			before += b
			after += a
		}
	}
	if files > 0 {
		m.log.Info("replays compressed", "files", files, "bytes_before", before, "bytes_after", after)
	}
}
