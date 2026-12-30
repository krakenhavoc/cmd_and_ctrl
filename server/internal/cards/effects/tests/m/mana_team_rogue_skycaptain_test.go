package testsm

import (
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// mana_team_rogue_skycaptain_test.go — #8738 (eng13). Rogue Skycaptain's unpaid
// wages hand it to "an opponent". At a team table a teammate is not one
// (CR 102.3), so the prompt offers the two players of the other team and
// never the controller's teammate.
func TestRogueSkycaptainWagesNeverGoToATeammate(t *testing.T) {
	g := newTeamTollGame(t)
	me, mate, opp := teamTollSides(t, g)
	captain := effectstest.PushCatalogPermanent(g, me.ID, "Rogue Skycaptain", "Creature — Human Rogue Mercenary", "e600136a-8b4f-4725-a29e-021e0cfc7d0a", false)
	effectstest.BeginUpkeep(t, g, me.ID)
	effectstest.AnswerOpenOrderingIfAny(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountersOn(g, captain, "wage"); n != 1 {
		t.Fatalf("wage counters %d, want 1", n)
	}
	effectstest.AnswerPayUnless(t, g, me.ID, false)
	c := effectstest.LatestOptionPickFor(g, me.ID)
	if c == nil {
		t.Fatalf("no opponent prompt after declining the wages: %+v", g.PendingChoices)
	}
	var offered []string
	for _, o := range c.PickOptions {
		offered = append(offered, o.Label)
	}
	var want []string
	for _, p := range g.Seats {
		if g.IsOpponent(me.ID, p.ID) {
			want = append(want, p.Name)
		}
	}
	slices.Sort(offered)
	slices.Sort(want)
	if slices.Contains(offered, mate.Name) || !slices.Equal(offered, want) {
		t.Fatalf("offered %v, want the other team only %v (teammate %s)", offered, want, mate.Name)
	}
	effectstest.AnswerChoosePlayer(t, g, me.ID, opp)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ControllerOf(t, g, captain) != opp.ID {
		t.Error("the chosen opponent does not control Rogue Skycaptain")
	}
}
