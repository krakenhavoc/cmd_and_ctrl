package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap12_polis_seam_test.go — S82 GAP12 (#6479): "Rolls of the planar
// die don't affect <this>" (effects.PlanarDieRollsDontAffectThis). A plane's
// rows lent to a creature by the layer-6 text-box part (game.GiveTextBoxOf)
// trigger on the planar die like the plane's own do (CR 901.9b, 311.7); the
// suppressor keeps every roll away from its own object's rows alone, and
// leaves a resolving "chaos ensues" (CR 311.7) and the face-up plane alone.

var gap12Stairs = effectstest.PlaneFixture{Oracle: "7a425df4-7010-462e-9cb5-20389bac721c", Name: "Stairs to Infinity", TypeLine: "Plane — Xerex"}

const (
	gap12LentOracle       = "6f1f7b52-1d7e-4c55-9a51-9d3c1ee1a201" // test-only
	gap12UnaffectedOracle = "6f1f7b52-1d7e-4c55-9a51-9d3c1ee1a202" // test-only
)

// gap12HasFaceUpPlanesTextBoxes is a test-only layer-6 static: this
// creature has the text box of each face-up plane.
func gap12HasFaceUpPlanesTextBoxes() game.StaticAbility {
	return game.StaticAbility{
		Label:     "has the text box of each face-up plane",
		Layer:     game.Layer6Ability,
		AppliesTo: effects.SelfOnly,
		Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
			for _, p := range g.PlanarFaceUpCards() {
				game.GiveTextBoxOf(c, &p, source)
			}
		},
	}
}

// gap12Table is a Planechase game with Stairs to Infinity face up, in the
// active player's main phase, with two of the active player's creatures
// that have its text box: one plain, one that rolls of the planar die don't
// affect.
func gap12Table(t *testing.T) (g *game.Game, me *game.Player, plane, lent, unaffected uuid.UUID) {
	t.Helper()
	effectstest.RegisterForTest(t, effects.Spec{
		OracleID: gap12LentOracle, Name: "Lent Bear", Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{gap12HasFaceUpPlanesTextBoxes()},
	})
	effectstest.RegisterForTest(t, effects.Spec{
		OracleID: gap12UnaffectedOracle, Name: "Unaffected Bear", Completeness: effects.CompletenessFull,
		Static:             []game.StaticAbility{gap12HasFaceUpPlanesTextBoxes()},
		TriggerSuppressors: []game.TriggerSuppressor{effects.PlanarDieRollsDontAffectThis()},
	})
	g, up := effectstest.NewPlaneGame(t, gap12Stairs)
	effectstest.AdvanceToMain(t, g)
	me = g.Seats[g.Turn.ActiveSeat]
	lent = effectstest.GaPut(g, me.ID, "Lent Bear", "Creature — Bear", gap12LentOracle)
	unaffected = effectstest.GaPut(g, me.ID, "Unaffected Bear", "Creature — Bear", gap12UnaffectedOracle)
	g.BumpLayerVersionForTest()
	return g, me, up.InstanceID, lent, unaffected
}

func gap12Roll(t *testing.T, g *game.Game, roller uuid.UUID, face string) {
	t.Helper()
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventRollDie, Actor: roller, Sides: 6, PlanarFace: face})
	})
	g.RunStateChecksForTest()
}

func gap12Counts(g *game.Game, ids ...uuid.UUID) []int {
	out := make([]int, len(ids))
	for i, id := range ids {
		out[i] = effectstest.ItemsFromPlane(g, id)
	}
	return out
}

// A chaos roll triggers both of the plane's rows ("whenever you roll the
// planar die" and the chaos ability) on the plane and on the plain lent
// creature, and nothing on the creature the planar die doesn't affect.
func TestGap12PlanarDieRollsDontAffectTheSuppressorsOwnRows(t *testing.T) {
	g, me, plane, lent, unaffected := gap12Table(t)
	gap12Roll(t, g, me.ID, game.PlanarFaceChaos)
	got := gap12Counts(g, plane, lent, unaffected)
	if got[0] != 2 || got[1] != 2 || got[2] != 0 {
		t.Fatalf("after a chaos roll: plane %d, lent creature %d, unaffected creature %d items; want 2, 2, 0", got[0], got[1], got[2])
	}
}

// A blank roll is a roll too: "whenever you roll the planar die" triggers on
// the plane and the plain lent creature, not on the unaffected one.
func TestGap12BlankPlanarRollDoesNotAffectIt(t *testing.T) {
	g, me, plane, lent, unaffected := gap12Table(t)
	gap12Roll(t, g, me.ID, game.PlanarFaceBlank)
	got := gap12Counts(g, plane, lent, unaffected)
	if got[0] != 1 || got[1] != 1 || got[2] != 0 {
		t.Fatalf("after a blank roll: plane %d, lent creature %d, unaffected creature %d items; want 1, 1, 0", got[0], got[1], got[2])
	}
}

// A resolving "chaos ensues" is not a roll (CR 311.7): every chaos ability
// triggers, the unaffected creature's included, and the roll rows do not.
func TestGap12ChaosEnsuesFromAnEffectStillTriggersIt(t *testing.T) {
	g, me, plane, lent, unaffected := gap12Table(t)
	g.WithWriteLock(func() { g.ChaosEnsuesForEffect(me.ID, lent) })
	g.RunStateChecksForTest()
	got := gap12Counts(g, plane, lent, unaffected)
	if got[0] != 1 || got[1] != 1 || got[2] != 1 {
		t.Fatalf("after chaos ensued: plane %d, lent creature %d, unaffected creature %d items; want 1, 1, 1", got[0], got[1], got[2])
	}
}

// A numbered die is not the planar die: the suppressor leaves its own
// object's "whenever you roll a die" rows alone.
func TestGap12IsPlanarDieRollOnlyForPlanarFaces(t *testing.T) {
	if effects.IsPlanarDieRoll(game.Event{Kind: game.EventRollDie, Sides: 20, Amount: 20}) {
		t.Error("a d20 roll read as a roll of the planar die")
	}
	if !effects.IsPlanarDieRoll(game.Event{Kind: game.EventRollDie, Sides: 6, PlanarFace: game.PlanarFacePlaneswalk}) {
		t.Error("a planeswalker face read as no roll of the planar die")
	}
	if effects.IsPlanarDieRoll(game.Event{Kind: game.EventChaosEnsues}) {
		t.Error("an effect's chaos ensues read as a roll")
	}
}
