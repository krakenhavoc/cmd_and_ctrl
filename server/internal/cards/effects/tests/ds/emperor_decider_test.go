package testsds

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// CR 801.5c (ADR 0250 §11): "If an effect requires a choice and there's
// no player who can make that choice within its controller's range of
// influence, the closest appropriate player to its controller's left
// makes that choice." The rule's own example is Fact or Fiction cast by
// an emperor with no opponent in range. Here both opposing generals have
// left during the turn, so until the next turn begins (CR 801.2c) the
// opposing emperor, three seats away, is the only opponent and is out of
// range: nobody is asked to name the splitter, and the opposing emperor
// separates the piles.
func TestEmperorFactOrFictionClosestOpponentToTheLeftSplits(t *testing.T) {
	g := effectstest.NewEmperorCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	far := g.Seats[(me.Seat+3)%6]
	for _, k := range []int{2, 4} {
		g.Seats[(me.Seat+k)%6].Eliminated = true
	}
	effectstest.SeedFactOrFictionLibrary(me, "FF One", "FF Two", "FF Three", "FF Four", "FF Five")

	effectstest.CastCatalogSpell(t, g, "Fact or Fiction", "Instant", effectstest.FactOrFictionOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)

	if pick := effectstest.LatestOptionPickFor(g, me.ID); pick != nil {
		t.Fatalf("the controller was asked to name a splitter with nobody in range: %+v", pick)
	}
	if split := effectstest.LatestRevealPickFor(g, far.ID); split == nil || len(split.ChooseCards) != 5 {
		t.Fatalf("the opposing emperor, closest to the left, separates the five cards: %+v", g.PendingChoices)
	}
}

// CR 801.5a: with an opponent in range, the controller still names the
// splitter, and only from the opponents within range.
func TestEmperorFactOrFictionAsksWhenAnOpponentIsInRange(t *testing.T) {
	g := effectstest.NewEmperorCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	near := g.Seats[(me.Seat+2)%6]
	effectstest.SeedFactOrFictionLibrary(me, "FF One", "FF Two", "FF Three", "FF Four", "FF Five")

	effectstest.CastCatalogSpell(t, g, "Fact or Fiction", "Instant", effectstest.FactOrFictionOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)

	pick := effectstest.LatestOptionPickFor(g, me.ID)
	if pick == nil {
		t.Fatalf("the emperor names the splitter: %+v", g.PendingChoices)
	}
	if len(pick.PickOptions) != 2 {
		t.Fatalf("an emperor reaches both opposing generals and not the other emperor: %+v", pick.PickOptions)
	}
	effectstest.AnswerChoosePlayer(t, g, me.ID, near)
	if split := effectstest.LatestRevealPickFor(g, near.ID); split == nil {
		t.Fatalf("the chosen general separates the piles: %+v", g.PendingChoices)
	}
}
