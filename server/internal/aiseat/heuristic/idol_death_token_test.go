package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// idol_death_token_test.go is #8820: a sweep is priced less the creature
// tokens a victim's declared self_dies row leaves, so the catalog rows
// that declared none (Ancient Stone Idol's 6/12 Construct among them)
// were swept as if nothing came back.

// idolBoard is bot232's seed 12320503, round 4: the bot on 34 life with
// Sram, Senior Edificer; heuristic1 with a summoning-sick Ancient Stone
// Idol (11/11 after a -1/-1 counter), Dogged Detective and Hedron Crab;
// heuristic3 with Razorfield Ripper. In hand, Toxic Deluge, offered at
// X=3 (everything but the Idol) and X=11 (the Idol too).
func idolBoard(t *testing.T, declared bool) aiseat.Input {
	t.Helper()
	idol := creature(cardID(20), 1, "Ancient Stone Idol", 11, 11, keywords("flash", "trample"), withCost("{10}"))
	idol.TypeLine = "Artifact Creature — Golem"
	idol.SummoningSick = true
	row := protocol.AbilityRowView{Kind: "triggered", Label: "Create a 6/12 Construct", Dies: true}
	if declared {
		row.Purpose = &protocol.PurposeView{Fires: "self_dies", Tokens: 1, CreatureTokens: 1,
			CreatureTokenPower: 6, CreatureTokenToughness: 12, CreatureTokenKeywords: "trample"}
	}
	idol.AbilityRows = []protocol.AbilityRowView{row}
	bf := append(lands(4),
		creature(cardID(10), 0, "Sram, Senior Edificer", 2, 2, withCost("{1}{W}")),
		idol,
		creature(cardID(21), 1, "Dogged Detective", 2, 1, withCost("{1}{U}")),
		creature(cardID(22), 1, "Hedron Crab", 0, 2, withCost("{U}")),
		creature(cardID(30), 3, "Razorfield Ripper", 3, 3, withCost("{3}")),
	)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(34), withHand(toxicDeluge(cardID(1)))),
		newSeat(1, withLife(28)), newSeat(2, withLife(38)), newSeat(3, withLife(40))},
		withTurn(4, 0, "precombat_main"), withBattlefield(bf...))
	return input(0, v, passMove(0), delugeCast(t, cardID(1), 3), delugeCast(t, cardID(1), 11))
}

func delugePrice(t *testing.T, in aiseat.Input, index int) float64 {
	t.Helper()
	for _, c := range heuristic.New().Rank(context.Background(), in) {
		if c.Index == index {
			return c.Value
		}
	}
	t.Fatalf("no price for move %d", index)
	return 0
}

// With the Construct declared, the Deluge for X=11 is priced less the
// 6/12 it leaves heuristic1; the Deluge for X=3 kills no creature with a
// row, and its price is unchanged.
func TestTheDelugeIsPricedLessTheConstructAnIdolLeaves(t *testing.T) {
	bare, declared := idolBoard(t, false), idolBoard(t, true)
	if b, d := delugePrice(t, bare, 2), delugePrice(t, declared, 2); d > b-5 {
		t.Errorf("the Deluge for X=11 is priced %.2f with the Idol's row declared, %.2f without; want the 6/12 Construct charged", d, b)
	}
	if b, d := delugePrice(t, bare, 1), delugePrice(t, declared, 1); b != d {
		t.Errorf("the Deluge for X=3 is priced %.2f with the row, %.2f without; it kills no Idol", d, b)
	}
}
