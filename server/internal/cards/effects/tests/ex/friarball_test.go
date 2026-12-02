package testsex

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const friarballOracle = "141fb212-6115-4590-8807-5f2c1af091d2"

func TestFriarballIsRegisteredAndWhole(t *testing.T) {
	spec, ok := effects.Lookup(friarballOracle)
	if !ok {
		t.Fatal("Friarball is not registered")
	}
	if spec.Name != "Friarball" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

// friarballCast puts a card with the given mana cost in the active
// player's hand and casts it in a main phase.
func friarballCast(t *testing.T, g *game.Game, name, typeLine, oracle, cost string) uuid.UUID {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, OracleID: oracle, ManaCost: cost, Owner: me.ID, Controller: me.ID})
	effectstest.AdvanceToMain(t, g)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	return id
}

func friarballMonks(g *game.Game, me *game.Player) int {
	n, _ := effectstest.CountTokensNamed(g, me.ID, "Monk")
	return n
}

// Nothing else played this turn: no copies, one Monk.
func TestFriarballAloneMakesOneMonk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	friarballCast(t, g, "Friarball", "Sorcery", friarballOracle, "{3}{W}")
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if n := friarballMonks(g, me); n != 1 {
		t.Errorf("%d Monks, want 1", n)
	}
}

// Two spells of mana value 2 are one value; a land played is value 0.
// So two copies, three Monks.
func TestFriarballCopiesOncePerDifferentManaValue(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PlayLandFromHand(t, g, "Plains", "")
	for range 2 {
		friarballCast(t, g, "Test Bear", "Creature — Bear", "", "{1}{G}")
		effectstest.PassPriorityAroundTable(t, g)
	}
	friarballCast(t, g, "Friarball", "Sorcery", friarballOracle, "{3}{W}")
	for range 4 {
		effectstest.PassPriorityAroundTable(t, g)
	}
	if n := friarballMonks(g, me); n != 3 {
		t.Errorf("%d Monks, want 3 (values 2 and 0: two copies and the original)", n)
	}
}

// A second Friarball counts the first (mana value 4) but not itself.
func TestFriarballCountsOtherSpellsOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	friarballCast(t, g, "Friarball", "Sorcery", friarballOracle, "{3}{W}")
	for range 2 {
		effectstest.PassPriorityAroundTable(t, g)
	}
	friarballCast(t, g, "Friarball", "Sorcery", friarballOracle, "{3}{W}")
	for range 4 {
		effectstest.PassPriorityAroundTable(t, g)
	}
	if n := friarballMonks(g, me); n != 3 {
		t.Errorf("%d Monks, want 3 (the first makes one; the second counts value 4 once: one copy)", n)
	}
	// An opponent's spells are not yours.
	g2 := effectstest.NewCatalogGame(t)
	me2 := g2.Seats[g2.Turn.ActiveSeat]
	g2.WithWriteLock(func() {
		g2.TurnTally.SpellManaValues = append(g2.TurnTally.SpellManaValues,
			game.CastManaValueRecord{Player: g2.Seats[(g2.Turn.ActiveSeat+1)%4].ID, Spell: uuid.New(), ManaValue: 7})
	})
	friarballCast(t, g2, "Friarball", "Sorcery", friarballOracle, "{3}{W}")
	for range 2 {
		effectstest.PassPriorityAroundTable(t, g2)
	}
	if n := friarballMonks(g2, me2); n != 1 {
		t.Errorf("%d Monks after an opponent's spell, want 1", n)
	}
}
