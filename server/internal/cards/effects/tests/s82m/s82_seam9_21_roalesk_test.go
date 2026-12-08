package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S9-21 (#6479): Roalesk, Prime Specimen — conjure, cloak, and a turn-up row
// for as long as it remains face down.

const seam921Roalesk = "e7627740-ec16-4863-b004-3d3db1cd8720"

// seam921Pool is a two-card catalog pool: a creature with mana value 2 and an
// artifact with mana value 2, so the filter is what picks the creature.
type seam921Pool struct{ cards []game.Card }

func (p seam921Pool) CatalogCardFacts() []game.CatalogCardFacts {
	out := make([]game.CatalogCardFacts, 0, len(p.cards))
	for _, c := range p.cards {
		out = append(out, game.FactsOfCatalogCard(c))
	}
	return out
}

func (p seam921Pool) CatalogCardTemplate(oracleID string) (game.Card, bool) {
	for _, c := range p.cards {
		if c.OracleID == oracleID {
			return c, true
		}
	}
	return game.Card{}, false
}

func seam921WithPool(t *testing.T) {
	t.Helper()
	prev := game.CatalogCardPool
	game.CatalogCardPool = seam921Pool{cards: []game.Card{
		{Name: "Pool Creature", TypeLine: "Creature — Test", ManaCost: "{1}{G}", OracleID: "pool-creature-2", Power: 3, Toughness: 3},
		{Name: "Pool Artifact", TypeLine: "Artifact", ManaCost: "{2}", OracleID: "pool-artifact-2"},
	}}
	t.Cleanup(func() { game.CatalogCardPool = prev })
}

// seam921Cloaked lists the cloaked permanents `owner` controls.
func seam921Cloaked(g *game.Game, owner uuid.UUID) []game.Card {
	var out []game.Card
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == owner && c.FaceDownKind == game.FaceDownCloaked {
			out = append(out, c)
		}
	}
	return out
}

func TestSeam921RoaleskConjuresAndCloaksWithATurnUpRow(t *testing.T) {
	seam921WithPool(t)
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.B12Push(g, me.ID, "Roalesk, Prime Specimen", "Legendary Creature — Human Mutant", seam921Roalesk, 4, 5)
	down := effectstest.FdSeatFaceDown(g, me.ID)
	handBefore := me.Hand.Size()

	effectstest.MkmMPTurnFaceUp(t, g, me, down, "W", "C")
	effectstest.FillPoolColored(me, "G", 2)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerNumber(t, g, me.ID, 2)
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)

	cloaked := seam921Cloaked(g, me.ID)
	if len(cloaked) != 1 {
		t.Fatalf("%d cloaked permanents, want 1", len(cloaked))
	}
	if me.Hand.Size() != handBefore {
		t.Errorf("hand size %d, want %d: the conjured card should have been cloaked from it", me.Hand.Size(), handBefore)
	}
	id := cloaked[0].InstanceID
	if p, tough := effectstest.MkmMPPT(t, g, id); p != 2 || tough != 2 {
		t.Errorf("the cloaked permanent is %d/%d, want 2/2", p, tough)
	}
	idx, ref := effectstest.GrantedActivatedIndex(t, g, id)
	if idx < 0 {
		t.Fatal("the cloaked permanent lacks the turn-up row")
	}
	effectstest.FillPoolColored(me, "U", 1)
	effectstest.B16Activate(t, g, me.ID, id, idx, game.ActivateAbilityParams{Ref: ref, Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	// Turning it up triggers Roalesk again; decline with X = 0.
	if effectstest.PayAmountPrompt(g, me.ID) != nil {
		effectstest.AnswerNumber(t, g, me.ID, 0)
		effectstest.PassPriorityAroundTable(t, g)
	}
	up, ok := effectstest.BattlefieldCard(g, id)
	if !ok {
		t.Fatal("the creature left the battlefield")
	}
	if up.FaceDownKind != game.FaceDownNone {
		t.Fatal("the row did not turn the creature face up")
	}
	if up.Name != "Pool Creature" || !up.IsCreature() || up.ManaValue() != 2 {
		t.Errorf("the conjured card is %q (mana value %d), want a creature card with mana value 2", up.Name, up.ManaValue())
	}
	if i, _ := effectstest.GrantedActivatedIndex(t, g, id); i >= 0 {
		t.Error("the turn-up row outlived the face-down status")
	}
	if n := len(seam921Cloaked(g, me.ID)); n != 0 {
		t.Errorf("%d cloaked permanents after declining, want 0", n)
	}
}

func TestSeam921RoaleskPayingZeroConjuresNothing(t *testing.T) {
	seam921WithPool(t)
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.B12Push(g, me.ID, "Roalesk, Prime Specimen", "Legendary Creature — Human Mutant", seam921Roalesk, 4, 5)
	down := effectstest.FdSeatFaceDown(g, me.ID)
	effectstest.MkmMPTurnFaceUp(t, g, me, down, "W", "C")
	effectstest.FillPoolColored(me, "G", 2)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerNumber(t, g, me.ID, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(seam921Cloaked(g, me.ID)); n != 0 {
		t.Errorf("%d cloaked permanents after paying 0, want 0", n)
	}
	// An opponent's permanent turning up does not trigger it.
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	theirs := effectstest.FdSeatFaceDown(g, opp.ID)
	g.WithWriteLock(func() { g.TurnFaceUpForEffect(theirs, opp.ID, theirs) })
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.PayAmountPrompt(g, me.ID) != nil {
		t.Error("an opponent's permanent turned face up triggered Roalesk")
	}
}

func TestSeam921RoaleskIsRegistered(t *testing.T) {
	spec, ok := effects.Lookup(seam921Roalesk)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("Roalesk: %+v", spec)
	}
}
