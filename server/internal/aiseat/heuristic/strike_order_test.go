package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// strike_order_test.go pins #3615's Config.AttackStrikeOrder
// (strike_order.go): an attack is priced against each blocker the way
// combat damage is dealt.

func strikeOrderPolicy(on bool) *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.AttackStrikeOrder = on
	return heuristic.NewWithConfig(cfg)
}

// TestStrikeOrderSendsTheFirstStriker: a 3/3 first striker against a
// seat whose only blocker is a 3/3. Struck at once, the block trades,
// and the bot's commander is worth more than the Ogre, so the attack
// was priced below passing. In damage-step order the Ogre dies before
// it deals damage, so blocking only loses it, and the attack goes in.
func TestStrikeOrderSendsTheFirstStriker(t *testing.T) {
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(30)), newSeat(1, withLife(30)), newSeat(2, withLife(30)), newSeat(3, withLife(30))},
		withBattlefield(
			creature(cardID(10), 0, "Knight", 3, 3, keywords("first strike"), commander()),
			creature(cardID(20), 1, "Ogre", 3, 3),
			creature(cardID(30), 2, "Ogre", 3, 3),
			creature(cardID(40), 3, "Ogre", 3, 3),
		),
		withTurn(20, 0, "declare_attackers"),
	)
	in := input(0, v, passMove(0),
		attackMove(t, 0, cardID(10), 1), attackMove(t, 0, cardID(10), 2), attackMove(t, 0, cardID(10), 3),
	)
	off := decide(t, strikeOrderPolicy(false), in)
	if got := chose(t, in, off); got != "Pass priority" {
		t.Fatalf("knob off: chose %q (%s); want the old read, a trade not worth the commander", got, off.Reason)
	}
	on := decide(t, strikeOrderPolicy(true), in)
	if got := chose(t, in, on); !strings.HasPrefix(got, "Attack") {
		t.Fatalf("knob on: chose %q (%s); the first striker kills any Ogre before it strikes back", got, on.Reason)
	}
}

// TestStrikeOrderRespectsAFirstStrikeBlocker: the bot's 3/3 against a
// seat whose only blocker is a 2/2 first striker with deathtouch. Struck
// at once it is a trade; in damage-step order the attacker dies before
// it deals damage, so the attack loses a creature for nothing.
func TestStrikeOrderRespectsAFirstStrikeBlocker(t *testing.T) {
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(30)), newSeat(1, withLife(30)), newSeat(2, withLife(30)), newSeat(3, withLife(30))},
		withBattlefield(
			creature(cardID(10), 0, "Ogre", 3, 3),
			creature(cardID(20), 1, "Assassin", 1, 1, keywords("first strike", "deathtouch")),
			creature(cardID(30), 2, "Assassin", 1, 1, keywords("first strike", "deathtouch")),
			creature(cardID(40), 3, "Assassin", 1, 1, keywords("first strike", "deathtouch")),
		),
		withTurn(20, 0, "declare_attackers"),
	)
	in := input(0, v, passMove(0),
		attackMove(t, 0, cardID(10), 1), attackMove(t, 0, cardID(10), 2), attackMove(t, 0, cardID(10), 3),
	)
	pricedLoss := func(p *heuristic.Policy) string {
		d := decide(t, p, in)
		return chose(t, in, d) + " / " + d.Reason
	}
	if got := pricedLoss(strikeOrderPolicy(false)); !strings.HasPrefix(got, "Attack") {
		t.Fatalf("knob off: %s; want the old read, an even trade sent in", got)
	}
	if got := pricedLoss(strikeOrderPolicy(true)); !strings.HasPrefix(got, "Pass priority") {
		t.Fatalf("knob on: %s; the Assassin kills the Ogre before it deals damage", got)
	}
}
