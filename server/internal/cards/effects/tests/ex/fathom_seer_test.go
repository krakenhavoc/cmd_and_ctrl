package testsex

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const fathomSeerOracle = "ee042d57-dfca-4639-aa3f-7c7c9336ff57"

func TestFathomSeerIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(fathomSeerOracle)
	if !ok || spec.Name != "Fathom Seer" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec = %+v, %v", spec, ok)
	}
}

// seerTable casts Fathom Seer face down for {3} and resolves it beside
// `islands` Islands and a Swamp its controller controls.
func seerTable(t *testing.T, islands int) (*game.Game, *game.Player, uuid.UUID, []uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	var isl []uuid.UUID
	for i := 0; i < islands; i++ {
		isl = append(isl, effectstest.B12Permanent(g, me.ID, "Island", "Basic Land — Island"))
	}
	swamp := effectstest.B12Permanent(g, me.ID, "Swamp", "Basic Land — Swamp")
	seer := effectstest.RfdHandCard(me, "Fathom Seer", "Creature — Illusion", "{1}{U}", fathomSeerOracle, 1, 3)
	effectstest.FloatMana(t, g, me, "{C}{C}{C}")
	if err := g.CastSpell(me.ID, seer, game.CastSpellParams{AlternativeCost: "morph", Strict: true}); err != nil {
		t.Fatalf("cast face down: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c, ok := effectstest.BattlefieldCard(g, seer); !ok || !c.FaceDown {
		t.Fatal("the face-down Seer is not on the battlefield")
	}
	return g, me, seer, isl, swamp
}

// Morph—Return two Islands: both go to their owner's hand, the Seer turns
// face up, and its "when this is turned face up" draws two.
func TestFathomSeerReturnsTwoIslandsAndDrawsTwo(t *testing.T) {
	g, me, seer, isl, _ := seerTable(t, 2)
	before := len(me.Hand.Cards)
	if err := g.PerformSpecialAction(me.ID, seer, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true, ReturnIDs: isl}); err != nil {
		t.Fatalf("turn face up: %v", err)
	}
	for _, id := range isl {
		if !me.Hand.Contains(id) {
			t.Fatal("an Island did not return to its owner's hand")
		}
	}
	if c, _ := effectstest.BattlefieldCard(g, seer); c.FaceDown {
		t.Fatal("the Seer stayed face down")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(me.Hand.Cards); got != before+4 {
		t.Fatalf("hand = %d, want %d (two Islands and two cards drawn)", got, before+4)
	}
}

// The refusals: one Island, a Swamp, the same Island twice, an opponent's
// Island. Nothing is returned by a refused action.
func TestFathomSeerRefusesWhatCannotPay(t *testing.T) {
	g, me, seer, isl, swamp := seerTable(t, 2)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	theirs := effectstest.B12Permanent(g, opp.ID, "Island", "Basic Land — Island")
	for name, ids := range map[string][]uuid.UUID{
		"none":           nil,
		"one Island":     {isl[0]},
		"a Swamp":        {isl[0], swamp},
		"the same twice": {isl[0], isl[0]},
		"their Island":   {isl[0], theirs},
		"three":          {isl[0], isl[1], theirs},
	} {
		if err := g.PerformSpecialAction(me.ID, seer, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true, ReturnIDs: ids}); err == nil {
			t.Fatalf("%s: turned face up", name)
		}
	}
	for _, id := range append(isl, swamp, theirs) {
		if !g.Battlefield.Contains(id) {
			t.Fatal("a refused action returned a land")
		}
	}
}

// With one Island the action is not offered at all.
func TestFathomSeerIsNotOfferedWithOneIsland(t *testing.T) {
	g, me, seer, isl, _ := seerTable(t, 1)
	var offered bool
	g.WithWriteLock(func() {
		c, _ := effectstest.BattlefieldCard(g, seer)
		offered = len(g.SpecialActionsOfferedLocked(me.ID, c, game.ZoneBattlefield)) > 0
	})
	if offered {
		t.Fatal("turn face up offered with one Island")
	}
	if err := g.PerformSpecialAction(me.ID, seer, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true, ReturnIDs: isl}); err == nil {
		t.Fatal("turned face up with one Island")
	}
}

// An effect that turns it up pays nothing and still draws two.
func TestFathomSeerTurnedUpByAnEffectDrawsTwo(t *testing.T) {
	g, me, seer, isl, _ := seerTable(t, 0)
	_ = isl
	before := len(me.Hand.Cards)
	var turned bool
	g.WithWriteLock(func() { turned = g.TurnFaceUpForEffect(uuid.Nil, me.ID, seer) })
	if !turned {
		t.Fatal("the effect did not turn it up")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(me.Hand.Cards); got != before+2 {
		t.Fatalf("hand = %d, want %d", got, before+2)
	}
}
