package game

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// entry_exile_to_graveyard_test.go — ADR 0170 amendment 2026-11-30: an
// entry card choice over cards in EXILE, Ulamog's Despoiler's "As this
// creature enters, you may put two cards your opponents own from exile
// into their owners' graveyards. If you do, this creature enters with
// four +1/+1 counters on it."
//
// CR 614.12: the choice is made before the permanent enters, so the
// counters are on it as it arrives. CR 400.1: exile is one zone, shared.

// eegDespoilerShape registers the Despoiler's entry replacement on one
// card, without the catalog.
func eegDespoilerShape(g *Game, cardID, chooser uuid.UUID) {
	g.RegisterReplacementForTest(ReplacementEffect{
		Watches:         []EventKind{EventZoneMove},
		SelfReplacement: true,
		EntryOnly:       true,
		EntryCardChoice: &EntryCardChoice{
			Action:       EntryCardExileToGraveyard,
			OpponentsOwn: true,
			AllOrNone:    true,
			Min:          0,
			Max:          2,
			Then: func(_ *Game, ev *ReplacementEvent, picked []uuid.UUID) error {
				if len(picked) == 2 {
					ev.AddCounterAtETB(CounterPlusOne, 4)
				}
				return nil
			},
		},
		AppliesTo: func(ev *ReplacementEvent, _ *Game, _ *Card) bool {
			return ev.Kind == RepEventMove && ev.CardID == cardID && ev.NewZone == ZoneBattlefield
		},
		Controller: func(*ReplacementEvent, *Game, *Card) uuid.UUID { return chooser },
		Label:      "test: put two cards your opponents own from exile into graveyards",
	})
}

func eegExile(g *Game, owner uuid.UUID, name string) uuid.UUID {
	c := Card{InstanceID: uuid.New(), Name: name, TypeLine: "Sorcery", Owner: owner, Controller: owner}
	g.Exile.PushTop(c)
	return c.InstanceID
}

func eegPrompt(g *Game) *PendingChoice {
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == PendingChoiceEntryExileToGraveyard {
			return c
		}
	}
	return nil
}

// eegPut puts the creature from its owner's library onto the battlefield
// through a resumable entry.
func eegPut(t *testing.T, g *Game, me *Player) uuid.UUID {
	t.Helper()
	c := Card{InstanceID: uuid.New(), Name: "Despoiler", TypeLine: "Creature — Eldrazi Processor", Owner: me.ID, Controller: me.ID, Power: 5, Toughness: 5}
	me.Library.PushTop(c)
	g.mu.Lock()
	eegDespoilerShape(g, c.InstanceID, me.ID)
	err := g.PutCardsFromLibraryOntoBattlefieldKeyedForEffect([]uuid.UUID{c.InstanceID}, LibraryEntryOptions{Controller: me.ID},
		hookTail(func(*Game, TailOutcome) error { return nil }))
	g.mu.Unlock()
	if err != nil {
		t.Fatalf("put: %v", err)
	}
	return c.InstanceID
}

func eegPlusOnes(g *Game, id uuid.UUID) int {
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID == id {
			return c.Counters[CounterPlusOne]
		}
	}
	return -1
}

// TestEntryExileToGraveyardPutsTwoAndEntersWithCounters is the positive
// case: the prompt offers only cards an opponent owns, the two named go to
// their owners' graveyards, and the creature enters with the counters
// already on it (CR 614.12).
func TestEntryExileToGraveyardPutsTwoAndEntersWithCounters(t *testing.T) {
	g := newActiveGameWithSeats(t, 3)
	me, a, b := g.Seats[0], g.Seats[1], g.Seats[2]
	mine := eegExile(g, me.ID, "Mine")
	theirsA := eegExile(g, a.ID, "A's")
	theirsB := eegExile(g, b.ID, "B's")

	id := eegPut(t, g, me)
	p := eegPrompt(g)
	if p == nil {
		t.Fatal("no entry_exile_to_graveyard prompt")
	}
	if g.Battlefield.Contains(id) {
		t.Fatal("the creature entered before the choice (CR 614.12)")
	}
	if p.ChooseMin != 0 || p.ChooseMax != 2 {
		t.Errorf("bounds %d..%d, want 0..2", p.ChooseMin, p.ChooseMax)
	}
	for _, c := range p.ChooseCards {
		if c == mine {
			t.Error("a card the chooser owns was offered: \"your opponents own\"")
		}
	}
	if len(p.ChooseCards) != 2 {
		t.Fatalf("candidates %v, want the two opponents' cards", p.ChooseCards)
	}
	if err := g.ResolveEntryCardChoice(p.ID, me.ID, []uuid.UUID{theirsA, theirsB}); err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if !a.Graveyard.Contains(theirsA) || !b.Graveyard.Contains(theirsB) {
		t.Error("the named cards are not in their OWNERS' graveyards")
	}
	if !g.Exile.Contains(mine) {
		t.Error("the chooser's own exiled card moved")
	}
	if got := eegPlusOnes(g, id); got != 4 {
		t.Errorf("+1/+1 counters = %d, want 4", got)
	}
}

// TestEntryExileToGraveyardRefusesOneCard is the refusal: "you may put
// two" accepts none or two, never one. The prompt stays open after the
// refused answer, and the enumerator's window agrees.
func TestEntryExileToGraveyardRefusesOneCard(t *testing.T) {
	g := newActiveGame(t)
	me, a := g.Seats[0], g.Seats[1]
	x := eegExile(g, a.ID, "X")
	eegExile(g, a.ID, "Y")
	eegPut(t, g, me)
	p := eegPrompt(g)
	if p == nil {
		t.Fatal("no prompt")
	}
	var legal bool
	g.mu.RLock()
	legal = g.ChooseCardsPickLegalLocked(p, []uuid.UUID{x})
	g.mu.RUnlock()
	if legal {
		t.Error("the enumerator's window accepts a one-card answer")
	}
	if err := g.ResolveEntryCardChoice(p.ID, me.ID, []uuid.UUID{x}); !errors.Is(err, ErrChoiceSetRejected) {
		t.Fatalf("one card: err = %v, want ErrChoiceSetRejected", err)
	}
	if eegPrompt(g) == nil {
		t.Fatal("a refused answer consumed the prompt")
	}
	if !g.Exile.Contains(x) {
		t.Error("a refused answer moved a card")
	}
}

// TestEntryExileToGraveyardDeclineEntersWithoutCounters: an empty answer
// is the decline, and nothing moves.
func TestEntryExileToGraveyardDeclineEntersWithoutCounters(t *testing.T) {
	g := newActiveGame(t)
	me, a := g.Seats[0], g.Seats[1]
	x := eegExile(g, a.ID, "X")
	y := eegExile(g, a.ID, "Y")
	id := eegPut(t, g, me)
	p := eegPrompt(g)
	if p == nil {
		t.Fatal("no prompt")
	}
	if err := g.ResolveEntryCardChoice(p.ID, me.ID, nil); err != nil {
		t.Fatalf("decline: %v", err)
	}
	if !g.Exile.Contains(x) || !g.Exile.Contains(y) {
		t.Error("a declined choice moved a card")
	}
	if got := eegPlusOnes(g, id); got != 0 {
		t.Errorf("+1/+1 counters = %d, want 0 (entered: %v)", got, got >= 0)
	}
}

// TestEntryExileToGraveyardWithOneCandidateDoesNotAsk: two cards can't be
// put with only one an opponent owns, so the creature simply enters.
func TestEntryExileToGraveyardWithOneCandidateDoesNotAsk(t *testing.T) {
	g := newActiveGame(t)
	me, a := g.Seats[0], g.Seats[1]
	eegExile(g, a.ID, "Lonely")
	eegExile(g, me.ID, "Mine")
	id := eegPut(t, g, me)
	if eegPrompt(g) != nil {
		t.Fatal("asked with only one candidate")
	}
	if got := eegPlusOnes(g, id); got != 0 {
		t.Errorf("+1/+1 counters = %d, want 0 (on the battlefield)", got)
	}
}

// TestEntryExileToGraveyardIsClassified: the kind blocks the table while
// the entry is paused, and is a card-set pick over exile.
func TestEntryExileToGraveyardIsClassified(t *testing.T) {
	if !ChoiceBlocksTable(PendingChoiceEntryExileToGraveyard) {
		t.Error("the paused entry's prompt does not block the table")
	}
	if !IsCardSetPickKind(PendingChoiceEntryExileToGraveyard) {
		t.Error("not a card-set pick")
	}
	if z := entryCardChoiceZone(PendingChoiceEntryExileToGraveyard); z != ZoneExile {
		t.Errorf("zone %s, want exile", z)
	}
}
