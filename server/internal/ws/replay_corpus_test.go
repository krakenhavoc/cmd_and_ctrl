package ws

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestAReplayOfARealBoardSaysNoMoreThanLive is #7948 over whole frames: every
// restore point in the snapshot corpus, read by each seat and a spectator
// live and out of a replay line. Every string in the replay frame is one the
// live frame has under the same key. A log line's text may be a plainer one,
// so it is held to be no longer; and an order prompt's rows may be worded as
// one about a hidden card.
func TestAReplayOfARealBoardSaysNoMoreThanLive(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join("..", "game", "testdata", "snapshots", "*", "*.json"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no corpus: %v", err)
	}
	lines, kept, kinds := 0, 0, map[protocol.LogKind]bool{}
	for _, path := range paths {
		g := restoreCorpusFile(t, path)
		if filepath.Base(filepath.Dir(path)) != "real" {
			knowPublicCards(g)
		}
		full := protocol.ViewOfGame(g)
		raw, err := json.Marshal(protocol.SnapshotPayload{Game: full})
		if err != nil {
			t.Fatal(err)
		}
		viewers := []string{protocol.SpectatorViewerID}
		for _, s := range full.Seats {
			viewers = append(viewers, s.ID)
		}
		for _, viewer := range viewers {
			var line protocol.SnapshotPayload
			if err := json.Unmarshal(raw, &line); err != nil {
				t.Fatal(err)
			}
			live := protocol.FilterViewFor(full, viewer)
			replayed := protocol.FilterReplayViewFor(line.Game, viewer)
			if len(live.Log) != len(replayed.Log) {
				t.Fatalf("%s: %d live lines, %d replayed", path, len(live.Log), len(replayed.Log))
			}
			for i := range live.Log {
				lines++
				kinds[live.Log[i].Kind] = true
				if live.Log[i].Text == replayed.Log[i].Text {
					kept++
				} else if len(replayed.Log[i].Text) > len(live.Log[i].Text) {
					t.Errorf("%s, viewer %s: the replay reads %q, live %q", filepath.Base(path), viewer, replayed.Log[i].Text, live.Log[i].Text)
				}
				live.Log[i].Text, replayed.Log[i].Text = "", ""
			}
			have := map[[2]string]bool{}
			eachString(t, live, func(key, s string) { have[[2]string{key, s}] = true })
			seen := map[string]bool{}
			eachString(t, replayed, func(key, s string) {
				if key == "label" && s == "An effect of the card that is moving" {
					return
				}
				if s != "" && !have[[2]string{key, s}] && !seen[key] {
					seen[key] = true
					t.Errorf("%s, viewer %s: the replay has %s %q, live does not", filepath.Base(path), viewer, key, s)
				}
			})
		}
	}
	t.Logf("%d boards, %d lines of %d kinds, %d worded as live", len(paths), lines, len(kinds), kept)
}

// knowPublicCards makes every seat know the face-up cards in the public
// zones, as the engine does when a card gets there (game's
// markCardKnownInZoneLocked). A scripted board of the corpus puts its cards
// straight into a zone, which marks nobody; a real one needs no help.
func knowPublicCards(g *game.Game) {
	g.WithWriteLock(func() {
		var seats []uuid.UUID
		zones := []*game.Zone{g.Battlefield, g.Stack, g.Exile, g.PhasedOut}
		for _, p := range g.Seats {
			seats = append(seats, p.ID)
			zones = append(zones, p.Graveyard, p.Command)
		}
		for _, z := range zones {
			if z == nil {
				continue
			}
			for i := range z.Cards {
				if !z.Cards[i].FaceDown {
					z.Cards[i].AddKnowersAll(seats)
				}
			}
		}
	})
}

// eachString calls fn for every string in v's JSON, with the key it is under.
func eachString(t *testing.T, v any, fn func(key, s string)) {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var doc any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	var walk func(key string, v any)
	walk = func(key string, v any) {
		switch x := v.(type) {
		case string:
			fn(key, x)
		case []any:
			for _, c := range x {
				walk(key, c)
			}
		case map[string]any:
			for k, c := range x {
				walk(k, c)
			}
		}
	}
	walk("", doc)
}
