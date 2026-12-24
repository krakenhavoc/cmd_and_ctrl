package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// landfall_quest_test.go — #8005, Config.LandfallQuestCounters
// (landfall_quest.go): bot75's audit, seed 7507105 turn 6, cast Earthbender
// Ascension after two land drops and lost the quest counters they would
// have put on it.

var questOff = withConfig(func(c *heuristic.Config) { c.LandfallQuestCounters = false })

func earthbenderAscension() protocol.CardView {
	c := creature(cardID(22), 0, "Earthbender Ascension", 0, 0)
	c.TypeLine, c.ManaCost = "Enchantment", "{2}{G}"
	return withLandfallPayoff(c, protocol.LandfallPayoffView{QuestCounters: 1, QuestThreshold: 4})
}

func TestEarthbenderAscensionIsCastBeforeTheLand(t *testing.T) {
	in := payoffBeforeThisLand(t, 4, forest(cardID(30)), earthbenderAscension())
	wantLand(t, questOff, in, "the back-out reads no landfall row on the Ascension")
	wantFirst(t, heuristic.New(), in, "Cast Earthbender Ascension")
}
