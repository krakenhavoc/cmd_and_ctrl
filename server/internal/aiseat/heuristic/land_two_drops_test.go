package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_two_drops_test.go is Config.TaplandCountsDropsLeft (#9461): with two land
// drops left, a tapland is idle only when the untapped lands on offer,
// played together, buy no more this turn than the tapland and one of them.

func chooseLandDrops(t *testing.T, p *heuristic.Policy, drops int, lands, spells, bf []protocol.CardView) string {
	t.Helper()
	hand := append(append([]protocol.CardView(nil), lands...), spells...)
	me := newSeat(0, withHand(hand...))
	me.LandDropsPerTurn = drops
	v := newView([]protocol.PlayerView{me, newSeat(1)}, withBattlefield(bf...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0)}
	for i := range lands {
		moves = append(moves, landMove(t, 0, lands[i].InstanceID))
	}
	d := decide(t, p, input(0, v, moves...))
	for i := range lands {
		if moves[d.Index].Source.String() == lands[i].InstanceID {
			return lands[i].Name
		}
	}
	return moves[d.Index].Label
}

func tapland(id, name, produced string) protocol.CardView {
	c := namedLand(id, name, "Land", tapsFor(produced))
	c.Purpose = &protocol.PurposeView{LandEntry: "tapped"}
	return c
}

// #9461, seed 8700001 seat 2 turn 10 (Uro's escape gave a second drop):
// Forest and Mana Confluence untapped, Oracle of Mul Daya {3}{G} in hand.
// Island and Command Tower together cast it; the bot played Temple of
// Mystery, then Command Tower, and the Oracle waited.
func TestTaplandIsNotIdleWhenTwoUntappedDropsBuyACast(t *testing.T) {
	lands := []protocol.CardView{
		tapland(cardID(1), "Temple of Mystery", "{G|U}"),
		untappedLand(cardID(2), "Island", "Basic Land — Island", "{U}"),
		untappedLand(cardID(3), "Command Tower", "Land", "{W|U|B|R|G}"),
	}
	spells := []protocol.CardView{creature(cardID(4), 0, "Oracle of Mul Daya", 2, 2, withCost("{3}{G}"))}
	bf := []protocol.CardView{
		untappedLand(cardID(10), "Forest", "Basic Land — Forest", "{G}"),
		untappedLand(cardID(11), "Mana Confluence", "Land", "{W|U|B|R|G}"),
	}
	if got := chooseLandDrops(t, heuristic.New(), 2, lands, spells, bf); got == "Temple of Mystery" {
		t.Fatalf("played the tapland with two drops left; Island and Command Tower cast Oracle of Mul Daya")
	}
	// One drop left: no untapped land alone casts the Oracle, so the
	// tapland is the drop.
	if got := chooseLandDrops(t, heuristic.New(), 1, lands, spells, bf); got != "Temple of Mystery" {
		t.Fatalf("with one drop left played %s; the tapland costs this turn nothing", got)
	}
	cfg := heuristic.DefaultConfig()
	cfg.TaplandCountsDropsLeft = false
	if got := chooseLandDrops(t, heuristic.NewWithConfig(cfg), 2, lands, spells, bf); got != "Temple of Mystery" {
		t.Fatalf("with TaplandCountsDropsLeft off played %s; the test no longer shows the difference", got)
	}
}

// Two drops left and nothing the two untapped lands cast together: the
// tapland is still idle.
func TestTaplandStaysIdleWithTwoDropsAndNothingToCast(t *testing.T) {
	lands := []protocol.CardView{
		tapland(cardID(1), "Temple of Mystery", "{G|U}"),
		untappedLand(cardID(2), "Island", "Basic Land — Island", "{U}"),
		untappedLand(cardID(3), "Command Tower", "Land", "{W|U|B|R|G}"),
	}
	spells := []protocol.CardView{creature(cardID(4), 0, "Craterhoof Behemoth", 5, 5, withCost("{5}{G}{G}{G}"))}
	bf := []protocol.CardView{untappedLand(cardID(10), "Forest", "Basic Land — Forest", "{G}")}
	if got := chooseLandDrops(t, heuristic.New(), 2, lands, spells, bf); got != "Temple of Mystery" {
		t.Fatalf("played %s; no pair of drops casts anything, so the tapland goes first", got)
	}
}
