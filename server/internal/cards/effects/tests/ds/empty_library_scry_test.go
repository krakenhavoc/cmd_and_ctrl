package testsds

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CR 701.22d, 701.25d: "whenever you scry" and "whenever you surveil" trigger
// "even if some or all of those actions were impossible". Dimir Spybug's
// ruling: "It even triggers if you have no cards in your library."

const (
	emptyLookSpybug      = "3bb7041c-4f3e-4123-9181-3442ea0c98e8"
	emptyLookFlamespeak  = "ab0707fb-b404-433d-b845-0d50d01cd72e"
	emptyLookDeadlyVisit = "04a3bb42-0464-4638-a6ac-d5f412c222cc"
	emptyLookMagmaJet    = "2f292253-64d3-4cf2-881f-a3eea4fda388"
)

func TestSurveilOfAnEmptyLibraryTriggersDimirSpybug(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.Top100Opponent(g)
	bug := effectstest.B12Push(g, me.ID, "Dimir Spybug", "Creature — Insect", emptyLookSpybug, 1, 1)
	bear := effectstest.B12Push(g, opp.ID, "Bear", "Creature — Bear", "", 2, 2)
	me.Library.Cards = nil
	effectstest.CastCatalogSpell(t, g, "Deadly Visit", "Sorcery", emptyLookDeadlyVisit, effectstest.CardTarget(bear))
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountersOn(g, bug, game.CounterPlusOne); got != 1 {
		t.Errorf("the Spybug has %d counters after a surveil of an empty library, want 1", got)
	}
}

func TestScryOfAnEmptyLibraryTriggersFlamespeakerAdept(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.Top100Opponent(g)
	adept := effectstest.B12Push(g, me.ID, "Flamespeaker Adept", "Creature — Human Shaman", emptyLookFlamespeak, 2, 3)
	me.Library.Cards = nil
	effectstest.CastCatalogSpell(t, g, "Magma Jet", "Instant", emptyLookMagmaJet, []game.TargetRef{effectstest.PlayerTarget(opp.ID)})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.EffectivePower(t, g, adept); got != 4 {
		t.Errorf("the Adept has power %d after a scry of an empty library, want 4", got)
	}
}
