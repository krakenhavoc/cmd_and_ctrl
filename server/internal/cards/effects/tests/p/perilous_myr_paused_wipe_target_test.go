package testsp

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// perilous_myr_paused_wipe_target_test.go — data156 (round 11). A "dies"
// trigger's target pick raised inside a wipe that then pauses on its own
// prompt waits for that prompt, and is asked at the boundary after the
// resolution, against the board as it is then (CR 603.3, 603.3d).
//
// The Archenemy table that found it (seed 15640502, round 6): Necromantic
// Selection destroyed fifteen creatures, three Devil tokens among them,
// and paused on its caster's return pick. The Devils' "1 damage to any
// target" prompts were open beside it, still listing the creatures that
// had died with them. The bot picked Rampant Frogantua, in the graveyard
// by then, and the dispatcher refused it three times (game: illegal
// target).

const (
	pmPausedSelectionOracle = "b48a149c-aead-43b2-a99e-c964d6d28aa0" // Necromantic Selection
	pmPausedMyrOracle       = "f1e8f746-1837-4ea8-9a07-e57946883353" // Perilous Myr
)

func TestPerilousMyrDiesInAPausedWipeAndIsAskedAfterItWithTheBoardAsItIsThen(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.PushVanillaCreature(g, me.ID, "My Bear", 2, 2)
	theirs := effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 3, 3)
	myr := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Perilous Myr", OracleID: pmPausedMyrOracle,
		TypeLine: "Artifact Creature — Phyrexian Myr", Power: 1, Toughness: 1})

	effectstest.CastCatalogSpell(t, g, "Necromantic Selection", "Sorcery", pmPausedSelectionOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)

	pick := effectstest.LatestChooseCardsFor(g, me.ID)
	if pick == nil {
		t.Fatal("the wipe should pause on its caster's return pick")
	}
	var myrPrompt *game.PendingChoice
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoicePickTarget && c.Chooser == opp.ID {
			myrPrompt = c
		}
	}
	if myrPrompt == nil {
		t.Fatal("the Myr died, so its controller owes a target pick")
	}
	// While the resolution waits, the Myr's pick waits for the caster, and
	// an answer to it is refused as early, not taken against a stale list.
	if w := g.ChoiceWaitsFor(myrPrompt); w != me.ID {
		t.Fatalf("the Myr's pick waits for %v, want the caster %v", w, me.ID)
	}
	if err := g.ResolvePickTarget(myrPrompt.ID, opp.ID, game.TargetRef{Kind: game.TargetPlayer, ID: me.ID}); err == nil {
		t.Fatal("the Myr's pick was answered while the wipe it died in was still resolving")
	}

	if err := g.ResolveChooseCards(pick.ID, me.ID, []uuid.UUID{theirs}); err != nil {
		t.Fatal(err)
	}
	var after *game.PendingChoice
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoicePickTarget && c.Chooser == opp.ID {
			after = c
		}
	}
	if after == nil {
		t.Fatal("the Myr's pick should be asked once the wipe has resolved")
	}
	if w := g.ChoiceWaitsFor(after); w != uuid.Nil {
		t.Fatalf("the Myr's pick still waits for %v after the wipe resolved", w)
	}
	for _, dead := range []uuid.UUID{mine, myr} {
		if slices.Contains(after.PickTargetCards, dead) {
			t.Errorf("%v died in the wipe and is still offered: %v", dead, after.PickTargetCards)
		}
	}
	if !slices.Contains(after.PickTargetCards, theirs) {
		t.Errorf("the returned Bear is on the battlefield and should be offered: %v", after.PickTargetCards)
	}
	// Every offered answer is one the dispatcher takes.
	for _, id := range after.PickTargetCards {
		if err := g.Clone().ResolvePickTarget(after.ID, opp.ID, game.TargetRef{Kind: game.TargetCard, ID: id}); err != nil {
			t.Errorf("offered card %v was refused: %v", id, err)
		}
	}
	for _, id := range after.PickTargetPlayers {
		if err := g.Clone().ResolvePickTarget(after.ID, opp.ID, game.TargetRef{Kind: game.TargetPlayer, ID: id}); err != nil {
			t.Errorf("offered player %v was refused: %v", id, err)
		}
	}
	if err := g.ResolvePickTarget(after.ID, opp.ID, game.TargetRef{Kind: game.TargetCard, ID: theirs}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c, ok := effectstest.BattlefieldCard(g, theirs); !ok || c.DamageMarked != 2 {
		t.Errorf("the returned Bear should have 2 damage from the Myr: %+v", c)
	}
}
