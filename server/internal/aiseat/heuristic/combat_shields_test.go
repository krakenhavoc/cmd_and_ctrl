package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// combat_shields_test.go is #8670's Config.CombatSeesShields: a creature
// with a shield counter (CR 122.1c) or a live regeneration shield (CR
// 701.19a) doesn't die in combat.

func combatBlind(c *heuristic.Config) { c.CombatSeesShields = false }

func shieldCounter() cardOpt { return withCounters("shield", 1) }

func regenShield(cant bool) cardOpt {
	return func(c *protocol.CardView) {
		c.RegenerationShields = 1
		c.CantBeRegenerated = cant
	}
}

// attackInto is whether the bot swings its 2/2 deathtoucher at a seat
// whose only creature is an untapped 5/5 with opts.
func attackInto(t *testing.T, tweak func(*heuristic.Config), opts ...cardOpt) string {
	t.Helper()
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(30)), newSeat(1, withLife(30))},
		withBattlefield(
			creature(cardID(10), 0, "Snake", 2, 2, withAbilities("deathtouch")),
			creature(cardID(20), 1, "Wurm", 5, 5, opts...),
		),
		withTurn(9, 0, "declare_attackers"),
	)
	in := input(0, v, passMove(0), attackMove(t, 0, cardID(10), 1))
	return chose(t, in, decideWith(t, in, tweak))
}

// The deathtoucher's threat is that any block trades up. A shield counter
// prevents its damage, so the 5/5 blocks for free and the Snake dies.
func TestAttackHoldsADeathtoucherAgainstAShieldedBlocker(t *testing.T) {
	swing := "Attack Seat1 with " + cardID(10)
	if got := attackInto(t, nil); got != swing {
		t.Fatalf("no shield: chose %q, want the swing (the test no longer shows #8670)", got)
	}
	for name, opt := range map[string]cardOpt{"shield counter": shieldCounter(), "regeneration shield": regenShield(false)} {
		if got := attackInto(t, nil, opt); got == swing {
			t.Errorf("%s: swung the Snake into a 5/5 it can't kill", name)
		}
		if got := attackInto(t, combatBlind, opt); got != swing {
			t.Errorf("%s, switch off: chose %q, want the old swing", name, got)
		}
	}
	// A creature that can't be regenerated dies to the deathtouch.
	if got := attackInto(t, nil, regenShield(true)); got != swing {
		t.Errorf("can't be regenerated: chose %q, want the swing", got)
	}
}

// A 3/3 blocking a 3/3 attacker trades. With a shield counter on the
// attacker the block only loses the 3/3, so at a comfortable life total
// the bot takes the 3.
func TestBlockDoesNotTradeWithAShieldedAttacker(t *testing.T) {
	board := func(opts ...cardOpt) (string, string) {
		atk := creature(cardID(20), 1, "Ogre", 3, 3, append(opts, attacking(0))...)
		mine := []protocol.CardView{creature(cardID(1), 0, "Bear", 3, 3)}
		in := blockBoard(t, newSeat(0, withLife(30)), mine, []protocol.CardView{atk})
		on, _ := blockedOn(t, in, nil)
		off, _ := blockedOn(t, in, combatBlind)
		return on, off
	}
	if on, off := board(); on == "" || on != off {
		t.Fatalf("no shield: blocked %q, switch off %q; want the trade both ways", on, off)
	}
	on, off := board(shieldCounter())
	if on != "" {
		t.Errorf("shield counter: blocked %q, want no block", on)
	}
	if off == "" {
		t.Errorf("shield counter, switch off: no block; the test no longer shows #8670")
	}
}
