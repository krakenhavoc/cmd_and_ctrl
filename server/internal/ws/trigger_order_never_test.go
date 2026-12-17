package ws

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// trigger_order_never_test.go — #6721 (ADR 0018's #1968 owner decision
// 2, amended): a seat whose trigger-order mode is "never" gets each
// batch whose order could change the game in the order the view
// suggests (protocol/trigger_order_suggest.go), as an ADR 0127
// automatic answer the room gives at once, logged "(automatic)".

const (
	neverTempleOfMysteryOracle = "7e26f0b7-20e6-46d5-8130-d98c14d6aa29"
	neverTatyovaOracle         = "0715e860-3b3b-4331-9718-207973e94fee"
)

// neverTempleTatyova seats Tatyova, Benthic Druid for the active seat
// in the given trigger-order mode, then plays Temple of Mystery through
// the room: the Temple's scry and Tatyova's landfall draw trigger
// together. It returns the room, the game, the seat and the Temple's
// and Tatyova's instance IDs, and the view the play returned.
func neverTempleTatyova(t *testing.T, mode game.TriggerOrderMode) (*Room, *game.Game, *game.Player, uuid.UUID, uuid.UUID, protocol.GameView) {
	t.Helper()
	room, g := newAutoAnswerRoom(t)
	me := g.Seats[g.Turn.ActiveSeat]
	if err := g.SetTriggerOrderPreference(me.ID, mode); err != nil {
		t.Fatal(err)
	}
	ids, err := g.SpawnCards(me.ID, me.ID, game.ZoneBattlefield, game.Card{
		Name: "Tatyova, Benthic Druid", TypeLine: "Legendary Creature — Merfolk Druid", OracleID: neverTatyovaOracle,
	}, 1)
	if err != nil {
		t.Fatalf("spawn Tatyova: %v", err)
	}
	var temple uuid.UUID
	view, _, err := room.Apply(me.ID, func() error {
		temple = effectstest.PlayLandFromHand(t, g, "Temple of Mystery", neverTempleOfMysteryOracle)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return room, g, me, temple, ids[0], view
}

func TestNeverSeatGetsTheSuggestedTriggerOrder(t *testing.T) {
	room, g, me, temple, tatyova, view := neverTempleTatyova(t, game.TriggerOrderNever)
	if c := triggerOrderPromptOf(g, me.ID); c != nil {
		t.Fatalf("a never seat is left with a trigger-order prompt: %+v", c)
	}
	scry, draw := effectstest.TriggerOnStack(g, temple), effectstest.TriggerOnStack(g, tatyova)
	if scry == nil || draw == nil {
		t.Fatalf("want both triggers on the stack: Temple %v, Tatyova %v", scry, draw)
	}
	// The scry resolves first (the higher Seq is nearer the top), so
	// it sets up the draw.
	if scry.Seq <= draw.Seq {
		t.Errorf("Temple's scry (seq %d) is under Tatyova's draw (seq %d); want it to resolve first", scry.Seq, draw.Seq)
	}
	var line *protocol.LogEvent
	for i := range view.Log {
		if view.Log[i].Kind == protocol.LogAutoAnswer {
			line = &view.Log[i]
		}
	}
	if line == nil || line.Call != game.AutoAnswerCallOrder {
		t.Fatalf("no trigger-order auto_answer line: %+v", line)
	}
	if !strings.Contains(line.Text, "ordered Temple of Mystery") || !strings.HasSuffix(line.Text, "(automatic)") {
		t.Errorf("log text = %q, want the Temple first and (automatic)", line.Text)
	}
	// No standing answer was filed, so the line carries no key (and the
	// client offers no "Ask me next time" that would forget one).
	if line.AutoAnswerKey != "" {
		t.Errorf("auto_answer key = %q, want none", line.AutoAnswerKey)
	}
	top := room.undoStack[len(room.undoStack)-1]
	if top.caller != me.ID || !top.freeUndo || top.autoAnswered == uuid.Nil {
		t.Fatalf("top entry = caller %v free %v answered %v; want the chooser's, free", top.caller, top.freeUndo, top.autoAnswered)
	}

	// Undo: the prompt is back, asked by hand, with the suggestion, so
	// the player can still order it themselves.
	if view, _, err := room.Undo(me.ID); err != nil {
		t.Fatal(err)
	} else {
		reopened := triggerOrderPromptOf(g, me.ID)
		if reopened == nil || reopened.AskedByHand != game.AskedByHandUndone {
			t.Fatalf("after undo: prompt %+v, want it asked by hand", reopened)
		}
		mine := protocol.FilterViewFor(view, me.ID.String())
		var pv *protocol.PendingChoiceView
		for i := range mine.PendingChoices {
			if mine.PendingChoices[i].Kind == string(game.PendingChoiceTriggerOrder) {
				pv = &mine.PendingChoices[i]
			}
		}
		if pv == nil || len(pv.TriggerOrderSuggested) != 2 || pv.TriggerOrderSuggested[0] != scry.ID.String() {
			t.Fatalf("chooser's view of the reopened prompt = %+v, want the Temple suggested first", pv)
		}
	}
}

func TestAlwaysAskSeatIsStillAsked(t *testing.T) {
	_, g, me, _, _, _ := neverTempleTatyova(t, game.TriggerOrderAlways)
	c := triggerOrderPromptOf(g, me.ID)
	if c == nil {
		t.Fatal("an always-ask seat was not asked to order its triggers")
	}
	if c.AskedByHand != "" || g.TriggerOrderSuggested(c.ID) {
		t.Errorf("the always-ask prompt is marked for an automatic answer: %+v", c)
	}
}

func TestNeverSeatSingleTriggerHasNoPrompt(t *testing.T) {
	room, g := newAutoAnswerRoom(t)
	me := g.Seats[g.Turn.ActiveSeat]
	if err := g.SetTriggerOrderPreference(me.ID, game.TriggerOrderNever); err != nil {
		t.Fatal(err)
	}
	undoDepth := len(room.undoStack)
	var temple uuid.UUID
	view, _, err := room.Apply(me.ID, func() error {
		temple = effectstest.PlayLandFromHand(t, g, "Temple of Mystery", neverTempleOfMysteryOracle)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if c := triggerOrderPromptOf(g, me.ID); c != nil {
		t.Fatalf("a one-trigger batch raised a prompt: %+v", c)
	}
	if effectstest.TriggerOnStack(g, temple) == nil {
		t.Fatal("the Temple's scry is not on the stack")
	}
	for _, e := range view.Log {
		if e.Kind == protocol.LogAutoAnswer {
			t.Errorf("a one-trigger batch was answered automatically: %q", e.Text)
		}
	}
	if got := len(room.undoStack) - undoDepth; got != 1 {
		t.Errorf("%d undo entries for the play, want 1 (no automatic answer)", got)
	}
}

// queueLabelledForRoom queues one trigger per label for owner, in
// collected order, and runs the drain. It returns their IDs.
func queueLabelledForRoom(g *game.Game, owner uuid.UUID, ids *[]uuid.UUID, labels ...string) func() error {
	return func() error {
		g.WithWriteLock(func() {
			for i, l := range labels {
				id := uuid.New()
				*ids = append(*ids, id)
				g.PendingTriggers = append(g.PendingTriggers, &game.StackItem{
					ID:           id,
					Kind:         game.StackItemTriggered,
					Controller:   owner,
					Owner:        owner,
					SourceCardID: uuid.New(),
					Label:        l,
					Effect:       func(*game.Game, *game.StackItem) error { return nil },
					Body:         "catalog/triggered",
					Params:       game.EffectParams{Ability: &game.AbilityRef{Key: "row" + string(rune('a'+i)), Slot: game.AbilitySlotTriggered, Ref: "own:0", Name: l}},
				})
			}
		})
		g.RunStateChecksForTest()
		return nil
	}
}

// The discriminating case: the scry was collected FIRST, so left in the
// order it triggered it would resolve after the draw. The never seat's
// batch goes on the stack in the suggested order instead.
func TestNeverSeatReordersAScryCollectedBeforeTheDraw(t *testing.T) {
	room, g := newAutoAnswerRoom(t)
	me := g.Seats[g.Turn.ActiveSeat]
	if err := g.SetTriggerOrderPreference(me.ID, game.TriggerOrderNever); err != nil {
		t.Fatal(err)
	}
	var ids []uuid.UUID
	view, _, err := room.Apply(me.ID, queueLabelledForRoom(g, me.ID, &ids,
		"Temple of Mystery — scry 1",
		"Tatyova, Benthic Druid — gain 1 life and draw a card (landfall)",
	))
	if err != nil {
		t.Fatal(err)
	}
	if c := triggerOrderPromptOf(g, me.ID); c != nil {
		t.Fatalf("a never seat is left with a trigger-order prompt: %+v", c)
	}
	scry, draw := g.StackMeta[ids[0]], g.StackMeta[ids[1]]
	if scry == nil || draw == nil {
		t.Fatalf("want both triggers on the stack: scry %v, draw %v", scry, draw)
	}
	if scry.Seq <= draw.Seq {
		t.Errorf("the scry (seq %d) is under the draw (seq %d); want it to resolve first", scry.Seq, draw.Seq)
	}
	want := "ordered Temple of Mystery — scry 1, then Tatyova, Benthic Druid — gain 1 life and draw a card (landfall) (automatic)"
	found := false
	for _, e := range view.Log {
		if e.Kind == protocol.LogAutoAnswer && strings.Contains(e.Text, want) {
			found = true
		}
	}
	if !found {
		t.Errorf("no log line %q", want)
	}
}
