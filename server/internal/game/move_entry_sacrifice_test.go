package game

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// move_entry_sacrifice_test.go — ADR 0170 amendment 2026-11-30 (Land
// Equilibrium, #5458): "that player instead puts that land onto the
// battlefield then sacrifices a land of their choice". CR 614.6: the
// modified event is the entry followed by the sacrifice, declared on the
// entry and asked once the land has landed, never inside Replace.

// enterThenSacrificeALand is Land Equilibrium's replacement without its
// land-count condition: a land another player would put onto the
// battlefield enters, then that player sacrifices a land.
func enterThenSacrificeALand() ReplacementEffect {
	return ReplacementEffect{
		Watches: []EventKind{EventZoneMove},
		AppliesTo: func(ev *ReplacementEvent, g *Game, src *Card) bool {
			if src == nil || ev.Kind != RepEventMove || ev.NewZone != ZoneBattlefield {
				return false
			}
			c, ok := g.LookupCardForEffect(ev.CardID)
			return ok && c.IsLand() && ev.Actor != src.Controller
		},
		Replace: func(ev *ReplacementEvent, g *Game, src *Card) error {
			if len(g.PendingChoices) != 0 {
				return errors.New("a prompt was queued before Replace returned")
			}
			return g.SacrificeLandAfterReplacedEntryForEffect(ev, src.InstanceID, ev.Actor)
		},
		Controller: func(_ *ReplacementEvent, _ *Game, src *Card) uuid.UUID { return src.Controller },
		Label:      "enters, then sacrifice a land",
	}
}

func entrySacrificeBoard(t *testing.T, extra ...ReplacementEffect) (g *Game, me, opp *Player, oldLand, newLand uuid.UUID) {
	t.Helper()
	g = newActiveGameWithSeats(t, 3)
	me, opp = g.Seats[0], g.Seats[1]
	stubCatalogReplacements(t, map[string][]ReplacementEffect{
		"equilibrium": {enterThenSacrificeALand()},
		"extra":       extra,
	})
	pushReplacementSource(g, "equilibrium", me.ID)
	if len(extra) > 0 {
		pushReplacementSource(g, "extra", me.ID)
	}
	oldLand = pushLand(g, opp.ID, "Old Forest", "Basic Land — Forest")
	newLand = uuid.New()
	opp.Graveyard.PushTop(Card{InstanceID: newLand, Name: "New Island", TypeLine: "Basic Land — Island", Owner: opp.ID, Controller: opp.ID})
	return g, me, opp, oldLand, newLand
}

func returnLandToBattlefield(t *testing.T, g *Game, id uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.ReturnFromGraveyardForEffect(id, ZoneBattlefield); err != nil {
			t.Fatalf("ReturnFromGraveyardForEffect: %v", err)
		}
	})
}

// CR 614.6: the land enters first, and then its player is asked for a
// land, the entering land among the choices.
func TestEntrySacrificeIsAskedOnceTheLandHasLanded(t *testing.T) {
	g, _, opp, oldLand, newLand := entrySacrificeBoard(t)
	returnLandToBattlefield(t, g, newLand)
	if !g.Battlefield.Contains(newLand) {
		t.Fatal("the land did not enter")
	}
	p := sacrificePromptFor(g, opp.ID)
	if p == nil {
		t.Fatal("no sacrifice prompt after the modified entry")
	}
	offered := map[uuid.UUID]bool{}
	for _, id := range p.SacrificeOptions {
		offered[id] = true
	}
	if !offered[oldLand] || !offered[newLand] || len(offered) != 2 {
		t.Fatalf("options %v, want exactly the old and the entering land", p.SacrificeOptions)
	}
	if !g.Battlefield.Contains(newLand) {
		t.Error("the prompt was asked before the land had landed")
	}
	if err := g.ResolveSacrificeChoice(p.ID, opp.ID, oldLand); err != nil {
		t.Fatalf("ResolveSacrificeChoice: %v", err)
	}
	if !opp.Graveyard.Contains(oldLand) || !g.Battlefield.Contains(newLand) {
		t.Error("the chosen land was not sacrificed, or the entering land left")
	}
}

// CR 701.21a: the entering land is the player's to sacrifice too.
func TestEntrySacrificeMayTakeTheEnteringLand(t *testing.T) {
	g, _, opp, oldLand, newLand := entrySacrificeBoard(t)
	returnLandToBattlefield(t, g, newLand)
	p := sacrificePromptFor(g, opp.ID)
	if p == nil {
		t.Fatal("no sacrifice prompt")
	}
	if err := g.ResolveSacrificeChoice(p.ID, opp.ID, newLand); err != nil {
		t.Fatalf("ResolveSacrificeChoice: %v", err)
	}
	if !opp.Graveyard.Contains(newLand) || !g.Battlefield.Contains(oldLand) {
		t.Error("sacrificing the entering land put the wrong land away")
	}
}

// The refusals: a nonland is not "a land of their choice", the prompt is
// the sacrificing player's own, and the declaration is for entries only.
func TestEntrySacrificeRefusals(t *testing.T) {
	g, me, opp, _, newLand := entrySacrificeBoard(t)
	bear := pushBear(g, opp.ID)
	returnLandToBattlefield(t, g, newLand)
	p := sacrificePromptFor(g, opp.ID)
	if p == nil {
		t.Fatal("no sacrifice prompt")
	}
	if err := g.ResolveSacrificeChoice(p.ID, opp.ID, bear); err == nil {
		t.Error("a creature was accepted as a land of their choice")
	}
	if err := g.ResolveSacrificeChoice(p.ID, me.ID, newLand); err == nil {
		t.Error("another player answered the sacrifice")
	}
	if !g.Battlefield.Contains(bear) || !g.Battlefield.Contains(newLand) {
		t.Fatal("a refused answer sacrificed something")
	}
	g.WithWriteLock(func() {
		ev := &ReplacementEvent{Kind: RepEventMove, CardID: bear, OldZone: ZoneBattlefield, NewZone: ZoneGraveyard}
		if err := g.SacrificeLandAfterReplacedEntryForEffect(ev, uuid.Nil, opp.ID); !errors.Is(err, ErrInvalidParam) {
			t.Errorf("a leave declared a sacrifice: err = %v, want ErrInvalidParam", err)
		}
	})
}

// The replaced entry of the controller's own land is not modified, so
// nothing is asked.
func TestEntrySacrificeLeavesOtherEntriesAlone(t *testing.T) {
	g, me, _, _, _ := entrySacrificeBoard(t)
	own := uuid.New()
	me.Graveyard.PushTop(Card{InstanceID: own, Name: "Own Plains", TypeLine: "Basic Land — Plains", Owner: me.ID, Controller: me.ID})
	returnLandToBattlefield(t, g, own)
	if !g.Battlefield.Contains(own) {
		t.Fatal("the land did not enter")
	}
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == PendingChoiceSacrifice {
			t.Fatalf("a sacrifice was asked of %s for an unmodified entry", c.Chooser)
		}
	}
}

// An entry paused on a CR 616 question with the sacrifice already
// declared is a restore point, and the restored answer still asks it.
func TestAPausedEntryWithADeclaredSacrificeIsARestorePoint(t *testing.T) {
	g, _, opp, _, newLand := entrySacrificeBoard(t, enterTappedForTest("enters tapped A"), enterTappedForTest("enters tapped B"))
	returnLandToBattlefield(t, g, newLand)
	var frame *replacementResumeFrame
	g.WithWriteLock(func() {
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == PendingChoiceReplacementOrder {
				frame = c.replacementResume
			}
		}
	})
	if frame == nil || frame.ev == nil {
		t.Fatal("no paused CR 616 ordering prompt over the entry")
	}
	g.WithWriteLock(func() {
		frame.ev.sacrificeAfterEntry = []entrySacrificeInstruction{{Player: opp.ID}}
	})
	snap := throughJSON(t, g.CaptureSnapshot())
	if !snap.Restorable() {
		t.Fatalf("not a restore point: %+v", snap.Continuations)
	}
	restored, err := snap.RestoreStrict()
	if err != nil {
		t.Fatalf("RestoreStrict: %v", err)
	}
	for len(restored.PendingChoices) > 0 && restored.PendingChoices[0].Kind == PendingChoiceReplacementOrder {
		answerOnlyPrompt(t, restored)
	}
	if !restored.Battlefield.Contains(newLand) {
		t.Fatal("restored: the land did not enter")
	}
	if sacrificePromptFor(restored, restored.Seats[1].ID) == nil {
		t.Fatal("restored: the declared sacrifice was lost across the pause")
	}
}

// enterTappedForTest is an enters-tapped replacement on any land, so two
// of them beside the equilibrium make the entry ask a CR 616 question.
func enterTappedForTest(label string) ReplacementEffect {
	return ReplacementEffect{
		Watches: []EventKind{EventZoneMove},
		AppliesTo: func(ev *ReplacementEvent, g *Game, _ *Card) bool {
			if ev.Kind != RepEventMove || ev.NewZone != ZoneBattlefield {
				return false
			}
			c, ok := g.LookupCardForEffect(ev.CardID)
			return ok && c.IsLand()
		},
		Replace: func(ev *ReplacementEvent, _ *Game, _ *Card) error {
			ev.EntersTapped = true
			return nil
		},
		Controller: func(_ *ReplacementEvent, _ *Game, src *Card) uuid.UUID { return src.Controller },
		Label:      label,
	}
}
