package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// graveyard_pick_worth_test.go — #8158: a creature card a search puts into
// the bot's graveyard is priced as the reanimation that returns it will
// price it, so Gray Merchant's drain counts and not only its 2/4 body.

// The live window's shape (seed 10810500, round 15): a reanimation spell
// in hand, black permanents on the battlefield, and the choice between
// Gray Merchant and a bigger vanilla body, with the opponent low.
func TestEntombTakesTheReanimationTargetForWhatItDoes(t *testing.T) {
	gary := grayMerchant(cardID(1))
	wurm := creature(cardID(2), 0, "Craw Wurm", 6, 4, withCost("{4}{G}{G}"))
	hand := []protocol.CardView{sorcery(cardID(21), 0, "Reanimate", "{B}", reanimateBack)}
	devotion := creature(cardID(22), 0, "Phyrexian Obliterator", 5, 5, withCost("{B}{B}{B}{B}"))
	in := searchToYard(t, "Entomb — put a card into your graveyard", nil, hand, []protocol.CardView{devotion}, wurm, gary)
	in.View.Seats[1].Life = 5 // the drain of 6 kills
	checkPick(t, in, heuristic.New(), "take Gray Merchant of Asphodel")
	checkPick(t, in, withConfig(func(c *heuristic.Config) { c.GraveyardPickReturnedWorth = false }), "take Craw Wurm")
}

// The best creature already in the graveyard is read the same way: with
// Gray Merchant there already, a second copy of the plan is a backup, and
// the bigger body is a new target.
func TestEntombReadsTheGraveyardsBestByTheSameWorth(t *testing.T) {
	wurm := creature(cardID(2), 0, "Craw Wurm", 6, 4, withCost("{4}{G}{G}"))
	bear := creature(cardID(3), 0, "Grizzly Bears", 2, 2, withCost("{1}{G}"))
	hand := []protocol.CardView{sorcery(cardID(21), 0, "Reanimate", "{B}", reanimateBack)}
	yard := []protocol.CardView{grayMerchant(cardID(20))}
	in := searchToYard(t, "Entomb — put a card into your graveyard", yard, hand, nil, bear, wurm)
	checkPick(t, in, heuristic.New(), "take Craw Wurm")
}
