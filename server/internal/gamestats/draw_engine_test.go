package gamestats_test

import (
	"fmt"
	"math/rand/v2"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/gamestats"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/ws"
)

// draw_engine_test.go checks who drew (#9373) on games the engine played,
// so the batches and the frames are the ones it writes.

// allLose puts every listed player at 0 life, and the state-based check
// takes them out together.
func (r *replayTable) allLose(seats ...int) {
	r.t.Helper()
	if _, _, err := r.room.ApplyExternal(func() error {
		r.g.WithWriteLock(func() {
			for _, s := range seats {
				r.g.Seats[s].Life = 0
			}
		})
		r.g.RunStateChecksForTest()
		return nil
	}); err != nil {
		r.t.Fatalf("losing together: %v", err)
	}
}

func (r *replayTable) concede(seat int) {
	r.t.Helper()
	if _, _, err := r.room.Apply(r.ids[seat], func() error { return r.g.Concede(r.ids[seat]) }); err != nil {
		r.t.Fatalf("concede: %v", err)
	}
}

func (r *replayTable) record() gamestats.Game {
	r.t.Helper()
	view, log := protocol.FullLogOf(r.g, protocol.StatsLog)
	return gamestats.Compute(gamestats.Input{
		GameID: r.g.ID, View: view, Log: log, Outcome: r.g.OutcomeKind(), Source: gamestats.SourceLive, LogComplete: true,
		Now: time.Now(), Frames: gamestats.ReplayFile(r.room.ReplayPath(), r.g.ID.String()),
	})
}

type seatResult struct {
	result gamestats.Result
	place  int
}

func wantResults(t *testing.T, rec gamestats.Game, want ...seatResult) {
	t.Helper()
	if len(rec.Seats) != len(want) {
		t.Fatalf("%d seats, want %d", len(rec.Seats), len(want))
	}
	for i, w := range want {
		s := rec.Seats[i]
		if s.Result != w.result || s.Place == nil || *s.Place != w.place {
			t.Errorf("seat %d: %s, place %v; want %s, place %d", i, s.Result, s.Place, w.result, w.place)
		}
	}
}

func TestADrawIsForThoseWhoWentOutTogether(t *testing.T) {
	g := game.NewGame()
	var ids []uuid.UUID
	for _, name := range []string{"Ana", "Bo", "Cy", "Dee"} {
		p, err := g.AddPlayer(name, replayDeck())
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, p.ID)
	}
	if err := g.Start(rand.New(rand.NewPCG(7, 8))); err != nil {
		t.Fatal(err)
	}
	r := &replayTable{t: t, g: g, room: ws.NewRoom(g, nil, t.TempDir()), ids: ids}
	r.allLose(2)
	r.concede(0)
	r.allLose(1, 3)
	if g.OutcomeKind() != game.OutcomeDraw {
		t.Fatalf("outcome %q, want a draw", g.OutcomeKind())
	}
	if _, err := os.Stat(r.room.ReplayPath()); err != nil {
		t.Fatal(err)
	}
	wantResults(t, r.record(),
		seatResult{gamestats.ResultLoss, 3}, seatResult{gamestats.ResultDraw, 1},
		seatResult{gamestats.ResultLoss, 4}, seatResult{gamestats.ResultDraw, 1})
}

// matchReplayTable is a best-of-three between Ana and Bo.
func matchReplayTable(t *testing.T) *replayTable {
	t.Helper()
	g := game.NewGame()
	std, three := game.FormatStandard, 3
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{Format: &std, BestOf: &three}); err != nil {
		t.Fatal(err)
	}
	var ids []uuid.UUID
	for _, name := range []string{"Ana", "Bo"} {
		var deck []game.Card
		for i := 0; i < 60; i++ {
			deck = append(deck, game.NewCard(fmt.Sprintf("%s %d", name, i), uuid.Nil))
		}
		p, err := g.AddPlayer(name, deck)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, p.ID)
	}
	if err := g.Start(rand.New(rand.NewPCG(7, 8))); err != nil {
		t.Fatal(err)
	}
	return &replayTable{t: t, g: g, room: ws.NewRoom(g, nil, t.TempDir()), ids: ids}
}

func (r *replayTable) nextGame() {
	r.t.Helper()
	for _, id := range r.ids {
		if _, _, err := r.room.ApplyExternal(func() error { return r.g.SetSideboardReady(id, true) }); err != nil {
			r.t.Fatal(err)
		}
	}
}

func TestADrawnMatchIsADrawForBoth(t *testing.T) {
	draw := seatResult{gamestats.ResultDraw, 1}
	// Drawn at one win each: the last game has a loser.
	r := matchReplayTable(t)
	r.allLose(0, 1)
	r.nextGame()
	r.concede(1)
	r.nextGame()
	r.concede(0)
	if r.g.OutcomeKind() != game.OutcomeDraw {
		t.Fatalf("outcome %q, want a draw", r.g.OutcomeKind())
	}
	wantResults(t, r.record(), draw, draw)

	// The last game is itself drawn.
	r = matchReplayTable(t)
	r.concede(1)
	r.nextGame()
	r.concede(0)
	r.nextGame()
	r.allLose(0, 1)
	wantResults(t, r.record(), draw, draw)
}

// A match won on its first game, with the last one drawn: both players
// were out at the end, and the loser is second.
func TestAMatchWonBeforeADrawnGame(t *testing.T) {
	r := matchReplayTable(t)
	r.concede(1)
	r.nextGame()
	r.allLose(0, 1)
	r.nextGame()
	r.allLose(0, 1)
	view, log := protocol.FullLogOf(r.g, protocol.StatsLog)
	ana := 0
	wantResults(t, gamestats.Compute(gamestats.Input{View: view, Log: log, Outcome: r.g.OutcomeKind(), WinnerSeat: &ana}),
		seatResult{gamestats.ResultWin, 1}, seatResult{gamestats.ResultLoss, 2})
}
