package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// held_pick_test.go is #6767's Config.KeepBestPick: a removal card the
// bot casts now goes at its best pick, even when the hold keeps that pick
// for an opponent's turn. Lost game A 11039 (#3615 round 11): Utter End
// at Sol Ring (3.60) in the bot's own main phase, Woe Strider (9.16)
// held.

func noBestPick() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.KeepBestPick = false
	return heuristic.NewWithConfig(c)
}

// pickTable: the bot (seat 0) holds Mortify on its own main phase with
// nothing to attack with. Seat 1 has a 6/6 Dragon, which the hold keeps
// for an opponent's turn, and an enchantment with a triggered row, which
// it does not hold.
func pickTable(t *testing.T, active int, step string, opts ...func(*protocol.GameView)) (in aiseat.Input, dragonLabel, sigilLabel string) {
	t.Helper()
	dragon := creature(cardID(1), 1, "Dragon", 6, 6, func(c *protocol.CardView) {
		c.ManaCost = "{4}{R}{R}"
		c.Abilities = []string{"flying"}
	})
	sigil := enchantment(cardID(2), 1, "Sigil", "{1}{W}", func(c *protocol.CardView) {
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Gain 1 life"}}
	})
	mine := cardID(20)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(myMortify(mine))), newSeat(1), newSeat(2)},
		withBattlefield(append([]protocol.CardView{dragon, sigil}, manaLands(3, 0, 100)...)...),
		withTurn(9, active, step),
	)
	v.Turn.PriorityHolder = 0
	for _, o := range opts {
		o(&v)
	}
	dragonLabel, sigilLabel = "Mortify the Dragon", "Mortify the Sigil"
	return input(0, v, passMove(0),
		castMove(t, 0, mine, dragonLabel, cardTarget(dragon.InstanceID)),
		castMove(t, 0, mine, sigilLabel, cardTarget(sigil.InstanceID))), dragonLabel, sigilLabel
}

func TestRemovalCastNowGoesAtItsBestPick(t *testing.T) {
	in, dragon, sigil := pickTable(t, 0, "precombat_main")
	if got := chose(t, in, decide(t, noBestPick(), in)); got != sigil {
		t.Fatalf("without KeepBestPick the heuristic chose %q, want %q: the test shows nothing", got, sigil)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != dragon || !strings.Contains(d.Reason, "best pick") {
		t.Errorf("chose %q (%q), want %q: the card is spent now, so at the Dragon", got, d.Reason, dragon)
	}
}

// With no weaker pick on offer the hold is untouched: Mortify waits for an
// opponent's turn.
func TestBestPickLeavesAHoldAlone(t *testing.T) {
	in, dragon, _ := pickTable(t, 0, "precombat_main")
	in.Moves = in.Moves[:2]
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" || !strings.Contains(d.Reason, dragon) {
		t.Errorf("chose %q (%q), want a pass that holds %q", got, d.Reason, dragon)
	}
}

// Where the hold lets go of the Dragon (the end step before the bot's
// turn), the card goes at the Dragon.
func TestRemovalGoesAtItsBestPickWhenTheHoldLetsGo(t *testing.T) {
	in, dragon, _ := pickTable(t, 2, "end")
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != dragon {
		t.Errorf("chose %q, want %q", got, dragon)
	}
}

// attackerTable: an opponent's declare-attackers step. Seat 1 attacks
// the bot (on 40) with `atk`; its 6/6 flying Dragon stays home, held for
// a later window. The bot holds Mortify.
func attackerTable(t *testing.T, atk protocol.CardView) aiseat.Input {
	t.Helper()
	atk.AttackingTarget = seatID(0).String()
	atk.AttackingTargetKind = "player"
	mine := cardID(20)
	dragon := creature(cardID(1), 1, "Dragon", 6, 6, func(c *protocol.CardView) {
		c.ManaCost = "{4}{R}{R}"
		c.Abilities = []string{"flying"}
	})
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(myMortify(mine))), newSeat(1), newSeat(2)},
		withBattlefield(append([]protocol.CardView{dragon, atk}, manaLands(3, 0, 100)...)...),
		withTurn(9, 1, "declare_attackers"),
	)
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0),
		castMove(t, 0, mine, "Mortify the Dragon", cardTarget(dragon.InstanceID)),
		castMove(t, 0, mine, "Mortify the "+atk.Name, cardTarget(atk.InstanceID)))
}

func noAttackerPick() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.BestPickInCombat = false
	return heuristic.NewWithConfig(c)
}

// judged16 (#3615): Deadly Rollick at a 1/1 Plant attacking (+2.68) with
// Avenger of Zendikar at home (+51.50). A small attacker at a healthy bot
// is worth less than the card's best pick plus the life it saves, so the
// card goes at the best pick.
func TestRemovalAtASmallAttackerGoesAtTheBestPick(t *testing.T) {
	in := attackerTable(t, creature(cardID(3), 1, "Plant", 1, 1))
	if got := chose(t, in, decide(t, noAttackerPick(), in)); got != "Mortify the Plant" {
		t.Fatalf("without BestPickInCombat the heuristic chose %q, want the Plant: the test shows nothing", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Mortify the Dragon" || !strings.Contains(d.Reason, "best pick") {
		t.Errorf("chose %q (%q), want the Dragon at the card's best pick", got, d.Reason)
	}
}

// An attacker priced near the best pick is still answered now: removing
// it saves this combat's damage, which its price does not count.
func TestRemovalAtABigAttackerIsNotHeldForABetterPick(t *testing.T) {
	in := attackerTable(t, creature(cardID(3), 1, "Wurm", 6, 6))
	on, off := chose(t, in, decide(t, heuristic.New(), in)), chose(t, in, decide(t, noBestPick(), in))
	if on != off || on != "Mortify the Wurm" {
		t.Errorf("a 6/6 attacker at the bot: chose %q with KeepBestPick, %q without; want the Wurm", on, off)
	}
}

// An attack that kills the bot as it stands is answered at the attacker.
func TestRemovalAtALethalAttackerIsNotMoved(t *testing.T) {
	in := attackerTable(t, creature(cardID(3), 1, "Plant", 1, 1))
	in.View.Seats[0].Life = 1
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Mortify the Plant" {
		t.Errorf("at 1 life facing a 1/1: chose %q, want the Plant", got)
	}
}

func TestBaselineDoesNotKeepBestPick(t *testing.T) {
	if heuristic.BaselineConfig().KeepBestPick {
		t.Error("BaselineConfig keeps the best pick; it is the pre-S66 heuristic")
	}
	if !heuristic.DefaultConfig().KeepBestPick {
		t.Error("DefaultConfig does not keep the best pick (#6767)")
	}
	if heuristic.BaselineConfig().BestPickInCombat || !heuristic.DefaultConfig().BestPickInCombat {
		t.Error("BestPickInCombat is on in DefaultConfig and off in BaselineConfig (#6767)")
	}
}
