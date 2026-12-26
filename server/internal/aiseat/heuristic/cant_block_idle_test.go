package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cant_block_idle_test.go is #7627's Config.CantBlockNeedsBlocker: a
// "can't block this turn" on a creature that can't block this turn anyway
// is worth nothing.

func withoutCantBlockNeedsBlocker() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.CantBlockNeedsBlocker = false })
}

// TestCantBlockOnATappedCreatureIsNothing is judged52's Duct Crawler
// windows (judged-99c88904-1027-s3, judged-eb72e924-965-s3): in the bot's
// first main phase its "{1}{R}: Target creature can't block this creature
// this turn" was priced as removal of an opponent's tapped creature, and
// spent there. A tapped creature can't block (CR 509.1a), and nothing
// untaps it before this turn ends, so the bot passes; with the switch off
// it activates. The same restriction on a creature already barred from
// blocking is nothing too.
func TestCantBlockOnATappedCreatureIsNothing(t *testing.T) {
	src, theirs := cardID(1), cardID(2)
	for _, tc := range []struct {
		name string
		opt  func(*protocol.CardView)
	}{
		{"tapped", tapped()},
		{"already can't block", func(c *protocol.CardView) { c.Restrictions = append(c.Restrictions, "cant_block") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cards := append(twoPlains(), cantBlockRow(src), creature(theirs, 1, "Custodi Soulbinders", 3, 5, tc.opt),
				creature(cardID(3), 0, "Duct Crawler", 1, 1))
			v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(cards...), withTurn(6, 0, "precombat_main"))
			moves := []legal.Move{passMove(0), grantMove(t, src, theirs)}
			if i, why := decideOn(t, heuristic.New(), v, moves...); i != 0 {
				t.Errorf("picked %d (%s), want to pass", i, why)
			}
			if i, why := decideOn(t, withoutCantBlockNeedsBlocker(), v, moves...); i != 1 {
				t.Errorf("with the switch off picked %d (%s), want the old removal price to activate", i, why)
			}
		})
	}
}

// TestCantBlockOnAnUntappedCreatureKeepsItsPrice is the guard: on an
// untapped creature before blocks the switch changes nothing, with
// PriceCantBlock off (the removal price) and on (the attack it opens).
// A tapped creature whose declared -N/-N kills it is still removal.
func TestCantBlockOnAnUntappedCreatureKeepsItsPrice(t *testing.T) {
	src, theirs := cardID(1), cardID(2)
	cards := append(twoPlains(), cantBlockRow(src), creature(theirs, 1, "Their Wall", 4, 4))
	moves := []legal.Move{passMove(0), grantMove(t, src, theirs)}
	attacker := creature(cardID(3), 0, "Bear", 3, 3, attacking(1))
	for _, step := range []string{"precombat_main", "declare_attackers"} {
		v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(append(cards, attacker)...), withTurn(5, 0, step))
		if on, off := valueOf(t, heuristic.New(), v, 1, moves...), valueOf(t, withoutCantBlockNeedsBlocker(), v, 1, moves...); on != off {
			t.Errorf("%s: an untapped pick is priced %.2f with the switch and %.2f without; want the same", step, on, off)
		}
		withPrice := func(off bool) *heuristic.Policy {
			return withConfig(func(c *heuristic.Config) { c.PriceCantBlock = true; c.CantBlockNeedsBlocker = !off })
		}
		if on, off := valueOf(t, withPrice(false), v, 1, moves...), valueOf(t, withPrice(true), v, 1, moves...); on != off {
			t.Errorf("%s with PriceCantBlock: priced %.2f with the switch and %.2f without; want the same", step, on, off)
		}
	}
	shrink := granter(src, "{1}{R}: Target creature gets -2/-2 and can't block this turn.", "harm", &protocol.PumpView{Toughness: -2, Power: -2, CantBlock: true})
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(append(twoPlains(), shrink, creature(theirs, 1, "Their Elf", 1, 1, tapped()))...), withTurn(5, 0, "postcombat_main"))
	if on, off := valueOf(t, heuristic.New(), v, 1, moves...), valueOf(t, withoutCantBlockNeedsBlocker(), v, 1, moves...); on != off || on < 1.0 {
		t.Errorf("a -2/-2 that kills a tapped 1/1 is priced %.2f with the switch and %.2f without; want the same removal price", on, off)
	}
}
