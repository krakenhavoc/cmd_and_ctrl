package testsms

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Night of the Flying Merfolk (Mystery Booster 2 playtest, S82 GAP8b, #6479),
// through the real catalog and the real turn cursor.

const nightMerfolkOracle = "ddcd5366-0a7d-4878-95b2-b3e3d12f8571"

func TestNightOfTheFlyingMerfolkIsRegisteredFull(t *testing.T) {
	effectstest.StdRegisteredFull(t, nightMerfolkOracle, "Night of the Flying Merfolk")
}

func nightMerfolkTokens(g *game.Game, owner uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Controller == owner && c.Name == "Merfolk" {
				out = append(out, c.InstanceID)
			}
		}
	})
	return out
}

func nightMerfolkCounters(g *game.Game, id uuid.UUID, kind string) int {
	n := -1
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == id {
				n = c.Counters[kind]
			}
		}
	})
	return n
}

// nightMerfolkToEndStep walks from a declared attack (or none) to seat's
// end step, with no blocks but `blocks` (blocker -> attacker), and settles
// the stack there.
func nightMerfolkToEndStep(t *testing.T, g *game.Game, seat int, blocks map[uuid.UUID]uuid.UUID) {
	t.Helper()
	if len(blocks) > 0 {
		effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
		for blocker, attacker := range blocks {
			if err := g.DeclareBlocker(blocker, attacker); err != nil {
				t.Fatalf("DeclareBlocker: %v", err)
			}
		}
	}
	effectstest.FinishBlockDeclarations(t, g)
	effectstest.AdvanceToStepOf(t, g, seat, game.StepEnd)
}

func TestNightOfTheFlyingMerfolkTellsItsStoryAtEachEndStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp, _ := effectstest.BlbB1Seats(g)
	seat := g.Turn.ActiveSeat
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	wall := effectstest.B12Creature(g, opp.ID, "Wall", "Creature — Wall", 0, 4)

	effectstest.AdvanceToMain(t, g)
	effectstest.FloatMana(t, g, me, "{C}{C}{U}")
	if err := effectstest.CastCatalogSpellErrStrict(t, g, "Night of the Flying Merfolk", "Enchantment — Saga", nightMerfolkOracle, nil); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	saga := effectstest.FindBattlefieldByName(g, "Night of the Flying Merfolk")
	if saga == uuid.Nil {
		t.Fatal("the Saga did not resolve onto the battlefield")
	}
	// Bedtime story: no lore counter as it enters, so no chapter I yet.
	if got := effectstest.LoreCountersOn(g, saga); got != 0 {
		t.Fatalf("the Saga entered with %d lore counters, want 0", got)
	}
	if n := len(nightMerfolkTokens(g, me.ID)); n != 0 {
		t.Fatalf("%d Merfolk before the end step, want 0", n)
	}

	// Chapter I at this turn's end step.
	effectstest.AdvanceToStepOf(t, g, seat, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LoreCountersOn(g, saga); got != 1 {
		t.Fatalf("%d lore counters after the first end step, want 1", got)
	}
	merfolk := nightMerfolkTokens(g, me.ID)
	if len(merfolk) != 2 {
		t.Fatalf("%d Merfolk after chapter I, want 2", len(merfolk))
	}
	for _, id := range merfolk {
		c, _ := g.LookupCardForEffect(id)
		if !c.IsCreature() || c.PowerForComparison() != 1 || c.CurrentToughness() != 1 || len(c.EffectiveColors()) != 1 || c.EffectiveColors()[0] != "U" {
			t.Errorf("a Merfolk token is not a 1/1 blue creature: %+v", c)
		}
	}

	// Next turn: the precombat main phase passes the Saga by. The Bear
	// attacks and stays tapped, so chapter II gives it a flying counter
	// and the untapped Merfolk none.
	effectstest.AdvanceToPrecombatMainOf(t, g, seat)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LoreCountersOn(g, saga); got != 1 {
		t.Fatalf("%d lore counters at the precombat main phase, want 1 (bedtime story)", got)
	}
	effectstest.DeclareAttack(t, g, opp.ID, bear)
	nightMerfolkToEndStep(t, g, seat, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LoreCountersOn(g, saga); got != 2 {
		t.Fatalf("%d lore counters after the second end step, want 2", got)
	}
	if got := nightMerfolkCounters(g, bear, game.CounterFlying); got != 1 {
		t.Errorf("the tapped Bear has %d flying counters, want 1", got)
	}
	for _, id := range merfolk {
		if got := nightMerfolkCounters(g, id, game.CounterFlying); got != 0 {
			t.Errorf("an untapped Merfolk has %d flying counters, want 0", got)
		}
	}
	if got := nightMerfolkCounters(g, wall, game.CounterFlying); got != 0 {
		t.Errorf("the opponent's Wall has %d flying counters, want 0", got)
	}

	// Next turn: the Bear and one Merfolk deal combat damage to the
	// opponent; the other Merfolk is blocked by the Wall and deals its
	// damage to a creature. Chapter III draws two, and the Saga is
	// sacrificed after it.
	effectstest.AdvanceToPrecombatMainOf(t, g, seat)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.DeclareAttack(t, g, opp.ID, bear, merfolk[0], merfolk[1])
	nightMerfolkToEndStep(t, g, seat, map[uuid.UUID]uuid.UUID{wall: merfolk[1]})
	hand := me.Hand.Size()
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != hand+2 {
		t.Errorf("hand %d -> %d after chapter III, want +2 (the Bear and the unblocked Merfolk)", hand, got)
	}
	if g.Battlefield.Contains(saga) {
		t.Error("the Saga was not sacrificed after chapter III")
	}
}

// Chapter III counts the creatures you control as it resolves: one that
// dealt combat damage to a player and then left the battlefield is not
// counted.
func TestNightOfTheFlyingMerfolkChapterThreeCountsCreaturesYouStillControl(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp, _ := effectstest.BlbB1Seats(g)
	seat := g.Turn.ActiveSeat
	stays := effectstest.B12Creature(g, me.ID, "Stays", "Creature — Bear", 2, 2)
	leaves := effectstest.B12Creature(g, me.ID, "Leaves", "Creature — Bear", 2, 2)
	saga := effectstest.PushCatalogPermanent(g, me.ID, "Night of the Flying Merfolk", "Enchantment — Saga", nightMerfolkOracle, false)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == saga {
				g.Battlefield.Cards[i].Counters = map[string]int{game.CounterLore: 2}
			}
		}
	})
	effectstest.DeclareAttack(t, g, opp.ID, stays, leaves)
	effectstest.FinishBlockDeclarations(t, g)
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, leaves); err != nil {
		t.Fatalf("move: %v", err)
	}
	effectstest.AdvanceToStepOf(t, g, seat, game.StepEnd)
	hand := me.Hand.Size()
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != hand+1 {
		t.Errorf("hand %d -> %d after chapter III, want +1 (only the creature still on the battlefield)", hand, got)
	}
}
