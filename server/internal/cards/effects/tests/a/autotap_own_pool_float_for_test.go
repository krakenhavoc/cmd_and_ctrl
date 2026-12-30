package testsa

import (
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_own_pool_float_for_test.go — own-pool (#10161, owner decision
// of 2026-12-30: "yes, float it"). A cast that names the card cast next
// (CastSpellParams.FloatFor) may tap a source that makes more than it
// needs and float the spare for that card. Seed 14710203's board: Sol
// Ring, a {G}/{U} rock, Simic Growth Chamber and a {G}/{U} land, and the
// plan Runic Armasaur {1}{G}{G} → Vorel of the Hull Clade {1}{G}{U}. The
// {G}/{U} sources stand in for Arcane Signet and Command Tower, which
// need a commander: as lands they tap the same way here.

const ownPoolChamberOracle = "046f5783-cc7b-416a-8cf6-2bcef9c2cc1a"

// ownPoolSolRingBoard is the board, Vorel in hand, and `others` more
// held cards. It returns Vorel.
func ownPoolSolRingBoard(t *testing.T, others ...[2]string) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g, me := tap101Board(t, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Sol Ring", "Artifact", effectstest.SolRingOracle, false)
	g.Battlefield.PushTop(game.Card{InstanceID: uuid.New(), Name: "Simic Growth Chamber", TypeLine: "Land",
		OracleID: ownPoolChamberOracle, Owner: me.ID, Controller: me.ID})
	effectstest.SeedManaLand(g, me.ID, "Signet Stand-in", "Land — Forest Island", "G", "U")
	effectstest.SeedManaLand(g, me.ID, "Tower Stand-in", "Land — Forest Island", "G", "U")
	var vorel uuid.UUID
	g.WithWriteLock(func() {
		vorel = effectstest.HandCardFull(me, "Vorel of the Hull Clade", "Legendary Creature — Human Merfolk", "{1}{G}{U}", "", []string{"G", "U"})
		for _, o := range others {
			effectstest.HandCardFull(me, o[0], "Artifact", o[1], "", nil)
		}
	})
	return g, me, vorel
}

// ownPoolCastsVorelNext casts Armasaur auto-tapped with `params`, then
// reports whether Vorel can be cast auto-tapped, once Armasaur has
// resolved, from what is left.
func ownPoolCastsVorelNext(t *testing.T, g *game.Game, me *game.Player, vorel uuid.UUID, params game.CastSpellParams) bool {
	t.Helper()
	effectstest.CastFromHandForTest(t, g, me, "Runic Armasaur", "Creature — Dinosaur", "{1}{G}{G}", "", params)
	// Armasaur resolves; the pool keeps its mana inside the step.
	effectstest.PassPriorityAroundTable(t, g)
	return g.CastSpell(me.ID, vorel, game.CastSpellParams{Strict: true, AutoTap: true}) == nil
}

// The issue's board with one more held card that Sol Ring and the rock
// keep payable if the Chamber pays instead: the judge weighs every held
// card and strands Vorel. Naming Vorel floats Sol Ring's second {C} for
// it. Without FloatFor Vorel is stranded on each of these boards.
func TestOwnPoolFloatForSplitsSolRingAcrossTwoCasts(t *testing.T) {
	for _, other := range [][2]string{{"Colourless Trinket", "{C}{C}"}, {"Blue Trinket", "{2}{U}"}, {"Eldrazi Trinket", "{C}{U}"}} {
		for _, floatFor := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/floatFor=%v", other[1], floatFor), func(t *testing.T) {
				g, me, vorel := ownPoolSolRingBoard(t, other)
				params := game.CastSpellParams{Strict: true, AutoTap: true}
				if floatFor {
					params.FloatFor = vorel
				}
				if got := ownPoolCastsVorelNext(t, g, me, vorel, params); got != floatFor {
					t.Fatalf("Vorel castable next = %v, want %v", got, floatFor)
				}
			})
		}
	}
}

// Guards: with Vorel the only held card the judge already floats the {C}
// for it, FloatFor naming a card not held changes nothing, and a cast
// whose board pays both without floating still does.
func TestOwnPoolFloatForGuards(t *testing.T) {
	t.Run("Vorel alone: floated with or without FloatFor", func(t *testing.T) {
		for _, floatFor := range []bool{true, false} {
			g, me, vorel := ownPoolSolRingBoard(t)
			params := game.CastSpellParams{Strict: true, AutoTap: true}
			if floatFor {
				params.FloatFor = vorel
			}
			if !ownPoolCastsVorelNext(t, g, me, vorel, params) {
				t.Errorf("floatFor=%v: Vorel not castable", floatFor)
			}
		}
	})
	t.Run("a FloatFor that names no held card is ignored", func(t *testing.T) {
		g, me, vorel := ownPoolSolRingBoard(t)
		params := game.CastSpellParams{Strict: true, AutoTap: true, FloatFor: uuid.New()}
		if !ownPoolCastsVorelNext(t, g, me, vorel, params) {
			t.Error("Vorel not castable")
		}
	})
	t.Run("the floated {C} empties at the step's end", func(t *testing.T) {
		g, me, vorel := ownPoolSolRingBoard(t, [2]string{"Colourless Trinket", "{C}{C}"})
		effectstest.CastFromHandForTest(t, g, me, "Runic Armasaur", "Creature — Dinosaur", "{1}{G}{G}", "",
			game.CastSpellParams{Strict: true, AutoTap: true, FloatFor: vorel})
		effectstest.MkWantPool(t, me, map[string]int{"C": 1})
		effectstest.MkAdvance(t, g)
		effectstest.MkWantPool(t, me, map[string]int{})
	})
}
