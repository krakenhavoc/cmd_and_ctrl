package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// devotion_drain_test.go — #6724: Gray Merchant of Asphodel's enters
// drain counts the bot's devotion to black, its own {B}{B} included,
// and the kill it makes is taken.

func grayMerchant(id string) protocol.CardView {
	c := creature(id, 0, "Gray Merchant of Asphodel", 2, 4)
	c.ManaCost = "{3}{B}{B}"
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Drain for your devotion to black"}}
	c.Purpose = &protocol.PurposeView{DevotionDrain: "B"}
	return c
}

func noDevotionDrains() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.DevotionDrains = false
	return heuristic.NewWithConfig(cfg)
}

// The A 5008 sw window (devotion-drain-93bbde3d-1553-s3): the last opponent on
// 3, Vindictive Vampire ({3}{B}{B}) on the bot's battlefield, Gray
// Merchant in hand. Its drain is 4 and the game; the bot recast Syr
// Konrad instead.
func TestGrayMerchantDrainIsTheKill(t *testing.T) {
	gary := grayMerchant(cardID(1))
	konrad := creature(cardID(2), 0, "Syr Konrad, the Grim", 5, 4)
	konrad.ManaCost = "{3}{B}{B}"
	vamp := creature(cardID(20), 0, "Vindictive Vampire", 4, 4, sick())
	vamp.ManaCost = "{3}{B}{B}"
	board := append(swamps(7, 40), vamp)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(gary, konrad)), newSeat(1, withLife(3))},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0),
		castMove(t, 0, cardID(1), "Cast Gray Merchant of Asphodel"),
		castMove(t, 0, cardID(2), "Cast Syr Konrad, the Grim"),
	}
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 1 {
		t.Fatalf("cast %q (%s), want Gray Merchant's drain for the kill", moves[i].Label, why)
	}
	// Off, the drain is not seen and Syr Konrad's bigger body wins, as
	// in the logged game.
	if i, why := decideOn(t, noDevotionDrains(), v, moves...); i == 1 || strings.Contains(why, "lethal") {
		t.Errorf("DevotionDrains off: cast %q (%s), want the window as logged", moves[i].Label, why)
	}

	// Without the Vampire the devotion is Gary's own 2: no kill at 3.
	v.Battlefield.Cards = swamps(7, 40)
	v.Battlefield.Count = len(v.Battlefield.Cards)
	if _, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "lethal") {
		t.Errorf("a drain of 2 into a seat at 3 is no kill: %s", why)
	}
}
