package lobby

// undone_draft_test.go: a draft match whose end the admin undid (#8260,
// ADR 0222).

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/db"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/draft"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/drafthistory"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

type undoDraft struct {
	*draftStack
	id, seat uuid.UUID
	room     *draft.Room
	db       *db.DB
	user     uuid.UUID
	token    string
}

// undoDraftAtRounds is a signed-in person and a bot, in round one.
func undoDraftAtRounds(t *testing.T, lim DraftMatchLimits) *undoDraft {
	t.Helper()
	s := newDraftStack(t)
	s.withRealBots(t)
	d, err := db.Open(context.Background(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	s.lobby.SetDraftRecorder(drafthistory.NewSQLStore(d))
	s.lobby.SetDraftMatchLimits(lim)
	tok, user := s.signIn(t, "Ian")
	if _, err := d.Exec(`INSERT INTO users (id, display_name, created_at, last_seen_at) VALUES (?, 'Ian', 1, 1)`, user.String()); err != nil {
		t.Fatal(err)
	}
	host := s.create(t, tok, `{"set":"syn","seats":2}`)
	u := &undoDraft{draftStack: s, id: host.Draft.ID, seat: s.draftSeatOf(t, host.Token), db: d, user: user, token: host.Token}
	s.call(t, http.MethodPost, "/draft/"+u.id.String()+"/start", host.Token, "")
	u.room = s.lobby.DraftRoom(u.id)
	pickEverything(t, u.room, u.seat)
	if err := u.room.SubmitDeck(u.seat, deckOf(t, u.room, u.seat)); err != nil {
		t.Fatal(err)
	}
	return u
}

// match is a round's table past its opening, where a concession can be
// undone, with the person's player and the bot's.
func (u *undoDraft) match(t *testing.T, round int) (e *gameEntry, me, bot uuid.UUID) {
	t.Helper()
	e, me = u.matchTable(t, u.id, u.seat, round)
	bot = e.draftMatch.players[0]
	if bot == me {
		bot = e.draftMatch.players[1]
	}
	playUntil(t, e.room, me, "the game proper", func() bool {
		return !e.room.LastActed(bot).IsZero() && !e.room.Game.OpeningRollOpen() && !e.room.ViewFor(me.String()).MulligansOpen
	})
	return e, me, bot
}

func (u *undoDraft) loses(t *testing.T, e *gameEntry, player uuid.UUID) {
	t.Helper()
	if _, _, err := e.room.Apply(player, func() error { return e.room.Game.Concede(player) }); err != nil {
		t.Fatalf("conceding: %v", err)
	}
}

func (u *undoDraft) undoEnd(t *testing.T, e *gameEntry) {
	t.Helper()
	if _, _, err := e.room.UndoBy(uuid.Nil, true); err != nil {
		t.Fatalf("admin undo: %v", err)
	}
	if e.room.Game.CurrentState() != game.StateActive {
		t.Fatal("the undo did not reopen the match")
	}
}

func (u *undoDraft) awaitRecord(t *testing.T, wins, losses int) {
	t.Helper()
	draftEventually(t, "the standings follow the match", func() bool {
		v, _ := u.room.View(u.seat)
		st := v.Play.Standings[v.You]
		return st.Wins == wins && st.Losses == losses && st.Draws == 0
	})
}

// awaitEnded waits for the lobby to record that e's match is over.
func (u *undoDraft) awaitEnded(t *testing.T, e *gameEntry) {
	t.Helper()
	draftEventually(t, "the table reads as ended", func() bool {
		u.lobby.mu.Lock()
		defer u.lobby.mu.Unlock()
		return e.meta.State == string(game.StateEnded)
	})
}

func (u *undoDraft) open(id uuid.UUID) bool {
	u.lobby.mu.Lock()
	defer u.lobby.mu.Unlock()
	return u.lobby.games[id] != nil
}

// The ending after an undone one is the match's result. The round already
// paired from the first one keeps its table.
func TestAnUndoneDraftMatchCountsItsNewEnding(t *testing.T) {
	t.Parallel()
	u := undoDraftAtRounds(t, DraftMatchLimits{})
	e, me, bot := u.match(t, 1)
	u.loses(t, e, me)
	u.awaitRecord(t, 0, 1)
	next, _ := u.matchTable(t, u.id, u.seat, 2)

	u.undoEnd(t, e)
	u.loses(t, e, bot)
	u.awaitRecord(t, 1, 0)
	if again, _ := u.matchTable(t, u.id, u.seat, 2); again != next {
		t.Error("round two was given another table")
	}
	if round, phase := u.roundOf(u.room, u.seat); round != 2 || phase != draft.PhaseRounds {
		t.Errorf("the draft is at round %d, %s", round, phase)
	}
}

// The last round's correction reaches a finished draft and the person's
// saved history.
func TestAnUndoneLastMatchCorrectsTheSavedDraft(t *testing.T) {
	t.Parallel()
	u := undoDraftAtRounds(t, DraftMatchLimits{})
	for round := 1; round < draft.MatchRounds; round++ {
		e, me := u.matchTable(t, u.id, u.seat, round)
		u.concede(t, e, me)
	}
	saved := func(want string) func() bool {
		return func() bool {
			var got string
			err := u.db.QueryRow(`SELECT result FROM draft_history_matches WHERE user_id = ? AND round = ?`, u.user.String(), draft.MatchRounds).Scan(&got)
			return err == nil && got == want
		}
	}
	e, me, bot := u.match(t, draft.MatchRounds)
	u.loses(t, e, me)
	draftEventually(t, "the loss is saved", saved("loss"))
	u.undoEnd(t, e)
	u.loses(t, e, bot)
	draftEventually(t, "the win replaces it", saved("win"))
	if _, phase := u.roundOf(u.room, u.seat); phase != draft.PhaseFinished {
		t.Errorf("the draft is %s, want finished", phase)
	}
}

// A reopened match's table outlives the time a finished one stays up, and
// is held to that time again once it has ended again.
func TestAReopenedDraftTableStaysWhileItIsPlayed(t *testing.T) {
	t.Parallel()
	const linger = 1500 * time.Millisecond
	u := undoDraftAtRounds(t, DraftMatchLimits{Linger: linger})
	e, me, bot := u.match(t, 1)
	u.loses(t, e, me)
	u.awaitRecord(t, 0, 1)
	u.undoEnd(t, e)
	time.Sleep(2 * linger)
	if !u.open(e.meta.ID) {
		t.Fatal("the table was closed while the match was in play")
	}
	u.loses(t, e, bot)
	u.awaitRecord(t, 1, 0)
	draftEventually(t, "the finished table goes", func() bool { return !u.open(e.meta.ID) })
}

// A reopened match nobody finishes is closed with the result it had, not
// a draw. The rounds after it stall too, and those are draws.
func TestAReopenedDraftMatchNobodyFinishesKeepsItsResult(t *testing.T) {
	t.Parallel()
	u := undoDraftAtRounds(t, DraftMatchLimits{Idle: 2 * time.Second})
	conn := u.dial(t, u.id, u.token)
	conn.next()
	conn.drain()
	e, me, _ := u.match(t, 1)
	u.loses(t, e, me)
	u.awaitRecord(t, 0, 1)
	u.undoEnd(t, e)
	waitLong(t, "the draft runs out", func() bool {
		_, phase := u.roundOf(u.room, u.seat)
		return phase == draft.PhaseFinished && !u.open(e.meta.ID)
	})
	v, _ := u.room.View(u.seat)
	if st := v.Play.Standings[v.You]; st.Losses != 1 || st.Draws != draft.MatchRounds-1 {
		t.Errorf("the record is %+v, want the first loss and two draws", st)
	}
}

func waitLong(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(60 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatalf("never happened: %s", what)
}

// The next round's table waits for a person who is replaying a reopened
// match, and never the other way round.
func TestTheNextRoundWaitsForAReopenedMatch(t *testing.T) {
	t.Parallel()
	u := undoDraftAtRounds(t, DraftMatchLimits{})
	e, me, _ := u.match(t, 1)
	u.loses(t, e, me)
	u.awaitRecord(t, 0, 1)
	n, _ := u.matchTable(t, u.id, u.seat, 2)
	// The standings and the table's own state are kept by two watchers,
	// and round two reads the second.
	u.awaitEnded(t, e)
	if u.lobby.replayingEarlierRound(n) {
		t.Fatal("round two waits for a match that is over")
	}
	u.undoEnd(t, e)
	draftEventually(t, "round two waits for the reopened match", func() bool { return u.lobby.replayingEarlierRound(n) })
	if u.lobby.replayingEarlierRound(e) {
		t.Fatal("the reopened match waits for a later one")
	}
}

// Leaving the draft concedes the reopened match as well as the round in
// play's.
func TestLeavingADraftConcedesAReopenedMatchToo(t *testing.T) {
	t.Parallel()
	u := undoDraftAtRounds(t, DraftMatchLimits{})
	e, me, _ := u.match(t, 1)
	u.loses(t, e, me)
	u.awaitRecord(t, 0, 1)
	n, _ := u.matchTable(t, u.id, u.seat, 2)
	u.undoEnd(t, e)
	draftEventually(t, "both matches are in play", func() bool { return len(u.lobby.draftMatchesOf(u.id, u.seat)) == 2 })
	u.lobby.concedeDraftMatches(u.id, u.seat)
	for _, g := range []*gameEntry{e, n} {
		if g.room.Game.CurrentState() != game.StateEnded {
			t.Errorf("round %d's match is still in play", g.draftMatch.round)
		}
	}
}
