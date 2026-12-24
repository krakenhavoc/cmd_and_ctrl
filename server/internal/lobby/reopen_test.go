package lobby

// reopen_test.go: a game that comes back from its end gets its bots
// back. ADR 0057 lets the admin undo past the end of a game, and a bot
// runner exits the moment its game ends.

import (
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/actions"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/ws"
)

// commitAs commits one action for seat as the hub does.
func commitAs(room *ws.Room, seat uuid.UUID, a actions.Action) error {
	a.Caller = seat
	fn := func() error { return actions.Dispatch(room.Game, a) }
	tag := ws.ActionTag{Type: a.Type, Actor: seat}
	var err error
	if actions.MintsNoUndo(room.Game, a.Type) {
		_, _, err = room.ApplyExternalAction(tag, fn)
	} else {
		_, _, err = room.ApplyAction(tag, fn)
	}
	return err
}

// playUntil plays seat's moves (a pass when there is one) until done,
// which must stay true once it is. A move refused because a bot moved
// first is tried again.
func playUntil(t *testing.T, room *ws.Room, seat uuid.UUID, what string, done func() bool) {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for !done() {
		if time.Now().After(deadline) {
			t.Fatalf("never happened: %s", what)
		}
		if moves := legal.EnumerateFor(room.Game, seat); len(moves) > 0 {
			mv := moves[0]
			for _, m := range moves {
				if m.Kind == legal.KindPass {
					mv = m
				}
			}
			if a, err := actions.Decode(mv.Type, mv.Player.String(), mv.Params); err == nil {
				_ = commitAs(room, seat, a)
			}
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func TestBotsComeBackWhenTheAdminUndoesPastTheEnd(t *testing.T) {
	l := newTestLobby(t)
	mgr := aiseat.NewManagerWithConfig(nil, aiseat.Config{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	l.SetBotHost(mgr)
	t.Cleanup(mgr.Shutdown)

	meta, err := l.Create("Undo past the end")
	if err != nil {
		t.Fatal(err)
	}
	_, human, err := l.Join(meta.ID, meta.InviteToken, "Ana")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.SetDeck(meta.ID, human, "deck", botDeck(60)); err != nil {
		t.Fatal(err)
	}
	_, bot, err := l.AddBot(meta.ID, "Bot 1", "random", "", "Mono Red", botDeck(60))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.Start(meta.ID); err != nil {
		t.Fatal(err)
	}
	room := l.RoomOf(meta.ID)
	playUntil(t, room, human, "the bot's first move after the opening hands", func() bool {
		return !room.LastActed(bot).IsZero() && !room.Game.OpeningRollOpen() && !room.ViewFor(human.String()).MulligansOpen
	})

	old := mgr.Runners(meta.ID)
	if len(old) != 1 {
		t.Fatalf("%d runners, want 1", len(old))
	}
	if err := commitAs(room, human, actions.Action{Type: actions.TypeConcede, Player: human}); err != nil {
		t.Fatalf("concede: %v", err)
	}
	select {
	case <-old[0].Done():
	case <-time.After(10 * time.Second):
		t.Fatal("the runner did not exit when the game ended")
	}

	if _, _, err := room.UndoBy(uuid.Nil, true); err != nil {
		t.Fatalf("admin undo: %v", err)
	}
	if got := room.Game.CurrentState(); got != game.StateActive {
		t.Fatalf("after the undo the game is %s", got)
	}
	undone := time.Now()
	playUntil(t, room, human, "the bot moving again after the undo", func() bool {
		return room.LastActed(bot).After(undone)
	})
	if n := len(mgr.Runners(meta.ID)); n != 1 {
		t.Errorf("%d runners on the bot's seat, want 1", n)
	}
}

// A seat a bot plays for its person comes back with the table's bots.
func TestAStandInComesBackWhenTheAdminUndoesPastTheEnd(t *testing.T) {
	s := newAwayStack(t)
	bo := s.bob.PlayerID
	s.at(10 * time.Minute)
	if _, err := s.l.AnswerAway(s.meta.ID, adminPrincipal(), true, bo, AwayActionStandIn); err != nil {
		t.Fatalf("hand-over: %v", err)
	}
	room := s.room()
	for _, seat := range []uuid.UUID{s.alice.PlayerID, s.carol.PlayerID} {
		concede(t, s.l, s.meta.ID, seat)
	}
	if got := room.Game.CurrentState(); got != game.StateEnded {
		t.Fatalf("the game is %s, want ended", got)
	}
	// The runner exits with the game.
	s.bots.mu.Lock()
	delete(s.bots.running, bo)
	s.bots.mu.Unlock()

	if _, _, err := room.UndoBy(uuid.Nil, true); err != nil {
		t.Fatalf("admin undo: %v", err)
	}
	draftEventually(t, "Bo's stand-in started again", func() bool {
		spec, ok := s.bots.runs(bo)
		return ok && spec.Tier == StandInTier
	})
}

// An archived table's bots stay stopped, and a table archived, or a seat
// taken back, while its bots are starting has them stopped again.
func TestAReopenedTableThatIsClosedKeepsNoBots(t *testing.T) {
	setup := func(t *testing.T) (*Lobby, *hookedStandIns, GameMeta, uuid.UUID) {
		t.Helper()
		s := newAwayStack(t)
		bo := s.bob.PlayerID
		s.at(10 * time.Minute)
		if _, err := s.l.AnswerAway(s.meta.ID, adminPrincipal(), true, bo, AwayActionStandIn); err != nil {
			t.Fatalf("hand-over: %v", err)
		}
		s.bots.mu.Lock()
		delete(s.bots.running, bo)
		s.bots.mu.Unlock()
		host := &hookedStandIns{fakeStandIns: s.bots}
		s.l.SetBotHost(host)
		return s.l, host, s.meta, bo
	}

	t.Run("archived before", func(t *testing.T) {
		l, host, meta, bo := setup(t)
		if _, err := l.SetArchived(meta.ID, true); err != nil {
			t.Fatal(err)
		}
		l.restartBotsAfterReopen(meta.ID, l.RoomOf(meta.ID))
		if _, ok := host.runs(bo); ok {
			t.Error("a bot was started on an archived table")
		}
	})
	t.Run("archived meanwhile", func(t *testing.T) {
		l, host, meta, _ := setup(t)
		host.beforeStart = func() {
			if _, err := l.SetArchived(meta.ID, true); err != nil {
				t.Error(err)
			}
		}
		l.restartBotsAfterReopen(meta.ID, l.RoomOf(meta.ID))
		// One stop is the archive's own, before the start; the other is
		// after it.
		host.fakeBotHost.mu.Lock()
		defer host.fakeBotHost.mu.Unlock()
		if n := len(host.fakeBotHost.stopped); n != 2 {
			t.Errorf("the table's bots were stopped %d times, want 2", n)
		}
	})
	t.Run("taken back meanwhile", func(t *testing.T) {
		l, host, meta, bo := setup(t)
		host.beforeStart = func() {
			if _, err := l.TakeBack(meta.ID, bo); err != nil {
				t.Error(err)
			}
		}
		l.restartBotsAfterReopen(meta.ID, l.RoomOf(meta.ID))
		if _, ok := host.runs(bo); ok {
			t.Error("the bot plays on in a seat its player took back")
		}
	})
}

// hookedStandIns runs beforeStart just before it starts a stand-in.
type hookedStandIns struct {
	*fakeStandIns
	beforeStart func()
}

func (h *hookedStandIns) StartStandIn(room *ws.Room, seat aiseat.SeatSpec) {
	if h.beforeStart != nil {
		h.beforeStart()
	}
	h.fakeStandIns.StartStandIn(room, seat)
}
