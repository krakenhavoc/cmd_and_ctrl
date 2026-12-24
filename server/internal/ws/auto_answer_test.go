package ws

import (
	"io"
	"log/slog"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// The owner's 2026-10-07 amendment: the chooser's own view says which
// automatic answer an undo would take back, and only while it is the
// top undo entry. Their notice greys its Undo from exactly that.
func TestRoomStampsTheTopAutomaticAnswerOnTheChoosersView(t *testing.T) {
	room, g := newAutoAnswerRoom(t)
	payer, other := g.Seats[0], g.Seats[1]
	if err := g.SetAutoAnswers(payer.ID, map[string]game.AutoAnswer{"tax": game.AutoAnswerNever}); err != nil {
		t.Fatal(err)
	}
	var declined int
	view, _, err := room.Apply(other.ID, queueTax(g, payer.ID, "tax", &declined))
	if err != nil {
		t.Fatal(err)
	}
	stamp := view.Seats[0].UndoAutoAnswer
	if stamp == 0 {
		t.Fatal("no undo_auto_answer on the chooser's seat")
	}
	var line *protocol.LogEvent
	for i := range view.Log {
		if view.Log[i].Kind == protocol.LogAutoAnswer {
			line = &view.Log[i]
		}
	}
	if line == nil || line.Seq != stamp {
		t.Fatalf("stamp %d does not name the auto_answer line %+v", stamp, line)
	}
	mine := protocol.FilterViewFor(view, payer.ID.String())
	theirs := protocol.FilterViewFor(view, other.ID.String())
	if mine.Seats[0].UndoAutoAnswer != stamp || theirs.Seats[0].UndoAutoAnswer != 0 {
		t.Error("the stamp is not private to the chooser")
	}
	keyOf := func(v protocol.GameView) string {
		for _, e := range v.Log {
			if e.Kind == protocol.LogAutoAnswer {
				return e.AutoAnswerKey
			}
		}
		return ""
	}
	if keyOf(mine) != "tax" || keyOf(theirs) != "" {
		t.Errorf("log key: chooser %q, other %q; want tax and none", keyOf(mine), keyOf(theirs))
	}
	// Another commit on top: the answer can no longer be undone alone.
	view, _, err = room.Apply(other.ID, func() error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	if view.Seats[0].UndoAutoAnswer != 0 {
		t.Error("the stamp outlived its place at the top of the undo stack")
	}
	// Undo that commit: the answer is on top again.
	if view, _, err = room.Undo(other.ID); err != nil {
		t.Fatal(err)
	}
	if view.Seats[0].UndoAutoAnswer != stamp {
		t.Error("the stamp did not come back with the answer on top")
	}
}

// auto_answer_test.go — ADR 0127 §4 and §6 at the room: a covered
// prompt a commit raises is answered as a commit of its own, stamped
// with the chooser and free to undo, and an undone answer is asked by
// hand.

// newAutoAnswerRoom is a two-seat room past the mulligan, with no hub
// and no socket — the browser-closed case is the only case here.
func newAutoAnswerRoom(t *testing.T) (*Room, *game.Game) {
	t.Helper()
	g := seedTestGame(t)
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatal(err)
		}
	}
	return NewRoom(g, slog.New(slog.NewTextHandler(io.Discard, nil)), t.TempDir()), g
}

var (
	// testTaxDeclines are the decline counters queueTax handed out, by the
	// ID its prompt carries (#4361 deleted the closure decline).
	testTaxDeclinesMu sync.Mutex
	testTaxDeclines   = map[uuid.UUID]*int{}

	// testTaxDecline bumps the counter its prompt's carried ID names.
	testTaxDecline = game.RegisterPayUnlessElse("test/4361-ws-tax-decline", func(_ *game.Game, r game.PayUnlessAnswer) error {
		if len(r.Carry) == 0 {
			return nil
		}
		testTaxDeclinesMu.Lock()
		defer testTaxDeclinesMu.Unlock()
		if n := testTaxDeclines[r.Carry[0]]; n != nil {
			*n++
		}
		return nil
	})
)

// queueTax queues a pay-unless to payer under key, the shape Rhystic
// Study's tax has, and reports when its decline branch runs.
func queueTax(g *game.Game, payer uuid.UUID, key string, declined *int) func() error {
	return func() error {
		g.WithWriteLock(func() {
			id := uuid.New()
			testTaxDeclinesMu.Lock()
			testTaxDeclines[id] = declined
			testTaxDeclinesMu.Unlock()
			_ = g.QueuePayUnlessKeyedForEffect(payer, uuid.Nil, "{1}", "Test — pay {1}?", testTaxDecline, []uuid.UUID{id})
			g.PendingChoices[len(g.PendingChoices)-1].AutoAnswerKey = key
		})
		return nil
	}
}

func TestRoomAnswersACoveredPromptAsItsOwnCommit(t *testing.T) {
	room, g := newAutoAnswerRoom(t)
	payer, other := g.Seats[0], g.Seats[1]
	if err := g.SetAutoAnswers(payer.ID, map[string]game.AutoAnswer{"tax": game.AutoAnswerNever}); err != nil {
		t.Fatal(err)
	}
	var declined int
	seqBefore := room.Seq()
	// The commit that raises the prompt is the OTHER seat's (a bot's
	// commit takes the same path).
	view, seq, err := room.Apply(other.ID, queueTax(g, payer.ID, "tax", &declined))
	if err != nil {
		t.Fatal(err)
	}
	if declined != 1 || len(g.PendingChoices) != 0 {
		t.Fatalf("prompt not answered: declined %d, open %d", declined, len(g.PendingChoices))
	}
	if len(view.PendingChoices) != 0 {
		t.Error("the returned frame still shows the prompt")
	}
	if seq != seqBefore+2 {
		t.Errorf("seq advanced %d, want 2 (the commit, then the answer)", seq-seqBefore)
	}
	if n := len(room.undoStack); n != 2 {
		t.Fatalf("undo entries = %d, want 2", n)
	}
	top := room.undoStack[1]
	if top.caller != payer.ID || !top.freeUndo || top.autoAnswered == uuid.Nil {
		t.Errorf("top entry = caller %v free %v answered %v; want the chooser's, free, naming the prompt",
			top.caller, top.freeUndo, top.autoAnswered)
	}
	if room.undoStack[0].caller != other.ID {
		t.Error("the raising commit's entry is not the raiser's")
	}
}

func TestRoomUndoOfAnAutomaticAnswerAsksByHand(t *testing.T) {
	room, g := newAutoAnswerRoom(t)
	payer, other := g.Seats[0], g.Seats[1]
	if err := g.SetAutoAnswers(payer.ID, map[string]game.AutoAnswer{"tax": game.AutoAnswerNever}); err != nil {
		t.Fatal(err)
	}
	var declined int
	if _, _, err := room.Apply(other.ID, queueTax(g, payer.ID, "tax", &declined)); err != nil {
		t.Fatal(err)
	}
	// Owner decision 8: free. A seat with no undos left can still take
	// it back.
	payer.UndosRemaining = 0
	if _, _, err := room.Undo(payer.ID); err != nil {
		t.Fatalf("chooser's undo of the automatic answer: %v", err)
	}
	if len(g.PendingChoices) != 1 {
		t.Fatalf("open prompts after undo = %d, want the tax back", len(g.PendingChoices))
	}
	tax := g.PendingChoices[0]
	if tax.AskedByHand != game.AskedByHandUndone {
		t.Errorf("AskedByHand = %q, want %q", tax.AskedByHand, game.AskedByHandUndone)
	}
	// The next commit does not answer it again.
	if _, _, err := room.Apply(other.ID, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	if len(g.PendingChoices) != 1 {
		t.Error("the next commit answered an undone prompt again")
	}
}

func TestRoomAnswersAfterALobbyCommitToo(t *testing.T) {
	room, g := newAutoAnswerRoom(t)
	payer := g.Seats[0]
	if err := g.SetAutoAnswers(payer.ID, map[string]game.AutoAnswer{"tax": game.AutoAnswerNever}); err != nil {
		t.Fatal(err)
	}
	var declined int
	if _, _, err := room.ApplyExternal(queueTax(g, payer.ID, "tax", &declined)); err != nil {
		t.Fatal(err)
	}
	if declined != 1 {
		t.Fatal("a prompt raised by a lobby commit was not answered")
	}
	if len(room.undoStack) != 1 || room.undoStack[0].caller != payer.ID {
		t.Errorf("undo stack = %d entries, want only the answer's, stamped with the chooser", len(room.undoStack))
	}
}

func TestRoomLeavesAPromptWithNoRule(t *testing.T) {
	room, g := newAutoAnswerRoom(t)
	g.Seats[0].ManaPool.AddMana(game.ManaToken{Color: "C"})
	var declined int
	if _, _, err := room.Apply(g.Seats[1].ID, queueTax(g, g.Seats[0].ID, "tax", &declined)); err != nil {
		t.Fatal(err)
	}
	if declined != 0 || len(g.PendingChoices) != 1 || len(room.undoStack) != 1 {
		t.Error("a prompt with no rule was answered")
	}
}

// #6804: a pay-unless its chooser can't pay is declined in a commit of
// its own, with no rule and no key; undoing it is free and asks by hand.
func TestRoomDeclinesAPromptThatCantBePaid(t *testing.T) {
	room, g := newAutoAnswerRoom(t)
	payer, other := g.Seats[0], g.Seats[1]
	var declined int
	if _, _, err := room.Apply(other.ID, queueTax(g, payer.ID, "", &declined)); err != nil {
		t.Fatal(err)
	}
	if declined != 1 || len(g.PendingChoices) != 0 || len(room.undoStack) != 2 {
		t.Fatalf("declined %d, open %d, undo entries %d; want 1, 0 and 2", declined, len(g.PendingChoices), len(room.undoStack))
	}
	payer.UndosRemaining = 0
	if _, _, err := room.Undo(payer.ID); err != nil {
		t.Fatalf("the payer's undo of the decline: %v", err)
	}
	if _, _, err := room.Apply(other.ID, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	if len(g.PendingChoices) != 1 || g.PendingChoices[0].AskedByHand != game.AskedByHandUndone {
		t.Error("the undone decline is not open and asked by hand")
	}
}

// #7492: a trigger whose target has one legal choice is aimed as a commit
// of its own, stamped with its controller and free to undo, and an undone
// pick is asked by hand from then on.
func TestRoomPicksATriggersOnlyTarget(t *testing.T) {
	room, g := newAutoAnswerRoom(t)
	me, other := g.Seats[0], g.Seats[1]
	const oracle = "test-7492-ws-only-target"
	source := game.Card{InstanceID: uuid.New(), Name: "Test Chupacabra", OracleID: oracle, TypeLine: "Creature — Beast", Owner: me.ID, Controller: me.ID}
	bear := game.Card{InstanceID: uuid.New(), Name: "Test Bear", TypeLine: "Creature — Bear", Owner: other.ID, Controller: other.ID}
	prev := game.CatalogTriggers
	t.Cleanup(func() { game.CatalogTriggers = prev })
	game.CatalogTriggers = func(id string) []game.TriggeredAbility {
		if id != oracle {
			return nil
		}
		return []game.TriggeredAbility{{
			Watches:   []game.EventKind{game.EventCast},
			AppliesTo: func(game.Event, *game.Card, game.Characteristic, *game.Game) bool { return true },
			Key:       "Test Chupacabra — destroy target creature an opponent controls",
			Effect:    func(*game.Game, *game.StackItem) error { return nil },
			Targets: &game.TargetSpec{
				Mode: "creature", Label: "target creature an opponent controls", Zones: []game.ZoneKind{game.ZoneBattlefield},
				CardOK: func(_ *game.Game, me uuid.UUID, c game.Card, _ game.ZoneKind) bool {
					return c.IsCreature() && c.Controller != me
				},
				Min: 1, Max: 1,
			},
		}}
	}
	g.Battlefield.PushTop(source)
	g.Battlefield.PushTop(bear)

	view, _, err := room.Apply(other.ID, func() error {
		g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventCast, Actor: other.ID}) })
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(g.PendingChoices) != 0 || len(room.undoStack) != 2 {
		t.Fatalf("open %d, undo entries %d; want 0 and 2", len(g.PendingChoices), len(room.undoStack))
	}
	if top := room.undoStack[1]; top.caller != me.ID || !top.freeUndo {
		t.Errorf("top entry = caller %v free %v, want the trigger's controller and free", top.caller, top.freeUndo)
	}
	if got := view.Log[len(view.Log)-1]; view.Seats[0].UndoAutoAnswer == 0 {
		t.Errorf("no undo_auto_answer on the controller's seat (last line %+v)", got)
	}
	me.UndosRemaining = 0
	if _, _, err := room.Undo(me.ID); err != nil {
		t.Fatalf("undoing the pick: %v", err)
	}
	for range 2 {
		if _, _, err := room.Apply(other.ID, func() error { return nil }); err != nil {
			t.Fatal(err)
		}
		if len(g.PendingChoices) != 1 || g.PendingChoices[0].Kind != game.PendingChoicePickTarget ||
			g.PendingChoices[0].AskedByHand != game.AskedByHandUndone {
			t.Fatalf("prompts = %+v, want the target asked by hand", g.PendingChoices)
		}
	}
	if err := g.ResolvePickTarget(g.PendingChoices[0].ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: bear.InstanceID}); err != nil {
		t.Fatalf("the player's own pick: %v", err)
	}
}
