package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// target_opponent_tokens_test.go is #10117's
// Config.PriceTargetOpponentTokens (target_opponent_tokens.go).

// rankCoppercoats prices Call the Coppercoats aimed at seat 1 (three
// creatures) and at seat 2 (none) in the end step before the bot's turn,
// where the hold lets it cast.
func rankCoppercoats(t *testing.T, cfg heuristic.Config) (atThree, atNone float64) {
	t.Helper()
	cc := coppercoats(cardID(20))
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, withHand(cc), landPlayed(1)),
			newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4)),
		},
		withBattlefield(append(manaLandsAnyColour(3),
			creature(cardID(30), 1, "Grizzly Bears", 2, 2),
			creature(cardID(31), 1, "Hill Giant", 3, 3),
			creature(cardID(32), 1, "Elvish Mystic", 1, 1))...),
		withTurn(9, 3, "end"),
	)
	v.Turn.PriorityHolder = 0
	in := input(0, v, passMove(0),
		castMove(t, 0, cc.InstanceID, coppercoatsLabel, playerTarget(1)),
		castMove(t, 0, cc.InstanceID, "Cast Call the Coppercoats targeting heuristic2", playerTarget(2)))
	got := map[int]float64{}
	for _, r := range heuristic.NewWithConfig(cfg).Rank(context.Background(), in) {
		got[r.Index] = r.Value
	}
	return got[1], got[2]
}

// Off, the cast keeps the flat price of a card with no amount (2.41 at
// seat 1, 1.80 at seat 2: the seats differ only in what the bot reads of
// them). On, three Soldiers from seat 1's three creatures are worth more
// than that, and naming seat 2, who controls none, makes nothing.
func TestCoppercoatsIsPricedByItsTargetsCreatures(t *testing.T) {
	off := heuristic.DefaultConfig()
	off.PriceTargetOpponentTokens = false
	offThree, offNone := rankCoppercoats(t, off)
	if offNone <= 0 {
		t.Fatalf("switch off: naming seat 2 priced %.2f; want the flat price above 0, the test shows nothing", offNone)
	}
	onThree, onNone := rankCoppercoats(t, heuristic.DefaultConfig())
	t.Logf("off: %.2f / %.2f, on: %.2f / %.2f", offThree, offNone, onThree, onNone)
	if onThree <= offThree {
		t.Errorf("three Soldiers priced %.2f, want above the flat %.2f", onThree, offThree)
	}
	if onNone >= offNone || onNone >= onThree {
		t.Errorf("naming a seat with no creatures priced %.2f (off %.2f, seat 1 %.2f), want below both", onNone, offNone, onThree)
	}
}
