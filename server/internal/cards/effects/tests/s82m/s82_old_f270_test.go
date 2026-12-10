package testss82m

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

func TestF270TeamSpiritPumpsOnlyTheTargetPlayersCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 3, 3)
	effectstest.CastCatalogSpell(t, g, "Team Spirit", "Instant", "28a2976b-11ba-4e7d-9411-8ba968125203", []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.LayeredCard(t, g, theirs); c.CurrentPower() != 4 || c.CurrentToughness() != 4 {
		t.Errorf("the target player's creature should be 4/4, got %d/%d", c.CurrentPower(), c.CurrentToughness())
	}
	if c := effectstest.LayeredCard(t, g, mine); c.CurrentPower() != 2 || c.CurrentToughness() != 2 {
		t.Errorf("my creature should stay 2/2, got %d/%d", c.CurrentPower(), c.CurrentToughness())
	}
}
