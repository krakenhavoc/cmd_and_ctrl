package testsds

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// emperorGeneralTurn is a six-seat Emperor table on a general's turn: the
// first turn is an emperor's (CR 809.4), and the seat to their left is a
// general, whose range of influence is 1 (CR 809.3a).
func emperorGeneralTurn(t *testing.T) *game.Game {
	t.Helper()
	g := effectstest.NewEmperorCatalogGame(t)
	effectstest.EndTurn(t, g)
	var r int
	g.WithWriteLock(func() { r = g.RangeOfInfluenceLocked(g.Seats[g.Turn.ActiveSeat]) })
	if r != 1 {
		t.Fatalf("seat %d's range is %d, want a general's 1", g.Turn.ActiveSeat, r)
	}
	return g
}

// toughnessOf is a battlefield creature's toughness after the layers, or
// -99 when it is gone.
func toughnessOf(g *game.Game, id uuid.UUID) (t int) {
	t = -99
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		if c, ok := g.LookupCardForEffect(id); ok && g.Battlefield.Contains(id) {
			t = c.CurrentToughness()
		}
	})
	return t
}

// CR 801.10 for a continuous effect over every matching permanent
// (#9146): "Spells and abilities can't affect objects or players outside
// their controller's range of influence." A general's Toxic Deluge ("All
// creatures get -X/-X until end of turn") shrinks the creatures of the
// general, of the players on either side, and nobody else's.
func TestEmperorToxicDelugeShrinksOnlyWithinRange(t *testing.T) {
	g := emperorGeneralTurn(t)
	me := g.Turn.ActiveSeat
	at := func(k int) uuid.UUID { return g.Seats[(me+k)%6].ID }
	in := []uuid.UUID{
		effectstest.PushWipeCreature(g, at(0), "Mine", "Creature — Bear", 5, 5),
		effectstest.PushWipeCreature(g, at(1), "Left", "Creature — Bear", 5, 5),
		effectstest.PushWipeCreature(g, at(5), "Right", "Creature — Bear", 5, 5),
	}
	out := []uuid.UUID{
		effectstest.PushWipeCreature(g, at(2), "Two Away", "Creature — Bear", 5, 5),
		effectstest.PushWipeCreature(g, at(3), "Across", "Creature — Bear", 5, 5),
		effectstest.PushWipeCreature(g, at(4), "Two Away Right", "Creature — Bear", 5, 5),
	}

	effectstest.CastWipe(t, g, "Toxic Deluge", "Sorcery", effectstest.ToxicDelugeOracle,
		game.CastSpellParams{XValue: 2})
	effectstest.PassPriorityAroundTable(t, g)

	for _, id := range in {
		if got := toughnessOf(g, id); got != 3 {
			t.Errorf("a creature in range has toughness %d, want 3 (5 - X)", got)
		}
	}
	for _, id := range out {
		if got := toughnessOf(g, id); got != 5 {
			t.Errorf("a creature out of range has toughness %d, want 5 (untouched)", got)
		}
	}
}

// The same rule for a static ability, whose set is read as each layer
// pass runs: a general's Elesh Norn, Grand Cenobite ("Creatures your
// opponents control get -2/-2") shrinks the opposing general next to
// them, and not the opposing emperor or general out of range.
func TestEmperorStaticOverMatchingPermanentsOnlyWithinRange(t *testing.T) {
	g := emperorGeneralTurn(t)
	me := g.Turn.ActiveSeat
	at := func(k int) *game.Player { return g.Seats[(me+k)%6] }
	var near, far *game.Player
	for _, k := range []int{1, 5} {
		if p := at(k); g.IsOpponent(at(0).ID, p.ID) {
			near = p
		}
	}
	for _, k := range []int{2, 3, 4} {
		if p := at(k); g.IsOpponent(at(0).ID, p.ID) {
			far = p
		}
	}
	if near == nil || far == nil {
		t.Fatalf("no opponent in range or out of it")
	}
	nearBear := effectstest.PushWipeCreature(g, near.ID, "Near", "Creature — Bear", 4, 4)
	farBear := effectstest.PushWipeCreature(g, far.ID, "Far", "Creature — Bear", 4, 4)
	effectstest.PushCatalogPermanent(g, at(0).ID, "Elesh Norn, Grand Cenobite",
		"Legendary Creature — Phyrexian Praetor", effectstest.B07EleshNornOracle, false)

	if got := toughnessOf(g, nearBear); got != 2 {
		t.Errorf("an opponent's creature in range has toughness %d, want 2", got)
	}
	if got := toughnessOf(g, farBear); got != 4 {
		t.Errorf("an opponent's creature out of range has toughness %d, want 4", got)
	}

	// Off the variant the same static reaches across the table.
	ffa := effectstest.NewCatalogGame(t)
	fb := effectstest.PushWipeCreature(ffa, ffa.Seats[2].ID, "Far", "Creature — Bear", 4, 4)
	effectstest.PushCatalogPermanent(ffa, ffa.Seats[0].ID, "Elesh Norn, Grand Cenobite",
		"Legendary Creature — Phyrexian Praetor", effectstest.B07EleshNornOracle, false)
	if got := toughnessOf(ffa, fb); got != 2 {
		t.Errorf("a free-for-all table: toughness %d, want 2", got)
	}
}
