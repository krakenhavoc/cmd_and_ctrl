package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cmdr_shield_hold_test.go is #7116's Config.HoldReadsCommanderDamage and
// Config.FlashShieldHolds (cmdr_shield_hold.go).

func lifeOnlyShields() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) {
		c.HoldReadsCommanderDamage = false
		c.FlashShieldHolds = false
	})
}

// selflessSquire is {3}{R} here (the test's lands make red), flash, and
// declares what its view declares: `prevent` and `makes_blocker`.
func selflessSquire(id string) protocol.CardView {
	c := creature(id, 0, "Selfless Squire", 1, 1, func(c *protocol.CardView) {
		c.ManaCost = "{3}{R}"
		c.Abilities = []string{"flash"}
		c.Purpose = &protocol.PurposeView{Answers: &[]string{"prevent", "makes_blocker"}}
	})
	return c
}

// morska is seat 1's commander: 7/8, can't be blocked, with 14 commander
// damage already dealt to the bot.
func morska(attacking bool) protocol.CardView {
	return creature(cardID(1), 1, "Morska", 7, 8, func(c *protocol.CardView) {
		c.IsCommander = true
		c.Restrictions = []string{"cant_be_blocked"}
		if attacking {
			c.AttackingTarget = seatID(0).String()
			c.AttackingTargetKind = "player"
		}
	})
}

// squireTable is 54206 A T8 cut down: the bot at 17 life with 14
// commander damage from Morska, six Mountains, Selfless Squire and a
// 6-mana Endbringer in hand, its own Bear on the battlefield. Seat 1 has
// 10 power in all, short of 17 life.
func squireTable(t *testing.T, active int, step string, attacking bool) (aiseat.Input, string, string) {
	t.Helper()
	squire := selflessSquire(cardID(20))
	endbringer := creature(cardID(21), 0, "Endbringer", 5, 5, func(c *protocol.CardView) { c.ManaCost = "{5}{R}" })
	bear := creature(cardID(5), 0, "Bear", 2, 2)
	imp := creature(cardID(2), 1, "Imp", 3, 3)
	me := newSeat(0, withHand(squire, endbringer), withLife(17))
	me.CommanderDamage = map[string]int{cardID(1): 14}
	v := newView(
		[]protocol.PlayerView{me, newSeat(1, withHandCount(3)), newSeat(2, withHandCount(3))},
		withBattlefield(append([]protocol.CardView{morska(attacking), imp, bear}, manaLands(6, 0, 100)...)...),
		withTurn(8, active, step),
	)
	v.Turn.PriorityHolder = 0
	const sq, eb = "Cast Selfless Squire", "Cast Endbringer"
	return input(0, v, passMove(0), castMove(t, 0, cardID(20), sq), castMove(t, 0, cardID(21), eb)), sq, eb
}

// 54206 A T8: the seat cast Endbringer and tapped out, one Morska hit from
// 21 commander damage. With the switches on it keeps Squire's mana open.
func TestHoldUpKeepsSquireAgainstLethalCommanderDamage(t *testing.T) {
	in, _, eb := squireTable(t, 0, "precombat_main", false)
	if got := chose(t, in, decide(t, lifeOnlyShields(), in)); got != eb {
		t.Fatalf("with the switches off chose %q; the test no longer shows the difference", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got == eb || !strings.Contains(d.Reason, "Selfless Squire") {
		t.Errorf("chose %q (%q), want to keep Selfless Squire's mana open", got, d.Reason)
	}
}

// Each switch alone: commander damage with no flash shield to hold, and a
// flash shield against a lethal attack by life.
func TestHoldUpNeedsBothCommanderDamageAndTheFlashShield(t *testing.T) {
	in, _, eb := squireTable(t, 0, "precombat_main", false)
	onlyCmdr := withConfig(func(c *heuristic.Config) { c.FlashShieldHolds = false })
	if got := chose(t, in, decide(t, onlyCmdr, in)); got != eb {
		t.Errorf("commander damage alone, no flash shield: chose %q, want %q", got, eb)
	}
	// Life 8: Morska's 7 unblocked and half the Imp's 3 reach it, so the flash shield is held
	// without reading commander damage.
	in.View.Seats[0].Life = 8
	in.View.Seats[0].CommanderDamage = nil
	onlyFlash := withConfig(func(c *heuristic.Config) { c.HoldReadsCommanderDamage = false })
	if d := decide(t, onlyFlash, in); chose(t, in, d) == eb {
		t.Errorf("a lethal attack by life: chose %q (%q), want Squire's mana kept", eb, d.Reason)
	}
}

// No lethal commander hit coming: Endbringer is cast.
func TestHoldUpDevelopsWhenTheCommanderIsShortOfLethal(t *testing.T) {
	in, _, eb := squireTable(t, 0, "precombat_main", false)
	in.View.Seats[0].CommanderDamage = map[string]int{cardID(1): 6}
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != eb {
		t.Errorf("chose %q (%q), want %q", chose(t, in, d), d.Reason, eb)
	}
}

// Seat 1's turn, Morska attacking unblocked after blockers: Squire is
// cast, not held for the end step before the bot's turn.
func TestSquireIsCastAgainstLethalCommanderDamage(t *testing.T) {
	in, sq, _ := squireTable(t, 1, "declare_blockers", true)
	if got := chose(t, in, decide(t, lifeOnlyShields(), in)); got == sq {
		t.Fatalf("with the switches off chose %q; the test no longer shows the difference", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != sq {
		t.Errorf("chose %q (%q), want %q", got, d.Reason, sq)
	}
}

func TestBaselineReadsShieldsByLifeOnly(t *testing.T) {
	b, d := heuristic.BaselineConfig(), heuristic.DefaultConfig()
	if b.HoldReadsCommanderDamage || b.FlashShieldHolds {
		t.Error("BaselineConfig reads commander damage or flash shields in the hold; it is the pre-S66 heuristic")
	}
	if !d.HoldReadsCommanderDamage || !d.FlashShieldHolds {
		t.Error("DefaultConfig does not read commander damage and flash shields in the hold (#7116)")
	}
}
