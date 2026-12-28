package testst

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const illegalTargetBear = "Creature — Bear"

// Necron Deathmark: the destroy runs after the mill, as a later step. The
// creature gained hexproof in response, so only the mill happens.
func TestNecronDeathmarkSparesACreatureThatGainedHexproof(t *testing.T) {
	g, me, opp := effectstest.FlipMain(t)
	victim := effectstest.B12Creature(g, opp.ID, "Victim", illegalTargetBear, 2, 2)
	effectstest.CastFromHandForTest(t, g, me, "Necron Deathmark", "Artifact Creature — Necron", "{0}", "45866598-4ee4-46b6-ade2-ffcdbe98e58f", game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	for _, ref := range []game.TargetRef{{Kind: game.TargetCard, ID: victim}, {Kind: game.TargetPlayer, ID: opp.ID}} {
		ch := effectstest.PickTargetPrompt(t, g)
		if err := g.ResolvePickTarget(ch.ID, ch.Chooser, ref); err != nil {
			t.Fatal(err)
		}
	}
	effectstest.HexproofInReply(t, g, opp, victim)
	milled := opp.Graveyard.Size()
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(victim) {
		t.Error("the creature with hexproof was destroyed")
	}
	if got := opp.Graveyard.Size() - milled; got != 3 {
		t.Errorf("the player milled %d cards, want 3", got)
	}
}
