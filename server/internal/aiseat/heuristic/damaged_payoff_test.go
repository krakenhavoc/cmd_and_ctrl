package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// damaged_payoff_test.go is #7099's Config.DamageFeedsPayoffs: damage
// that does not kill a creature is a loss when its controller is paid for
// it.

func damagePayoffBlind() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.DamageFeedsPayoffs = false })
}

func payingReckoner(id string, controller int, opts ...cardOpt) protocol.CardView {
	c := creature(id, controller, "Boros Reckoner", 3, 3, opts...)
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "It deals that much damage to any target", DamagedPayoff: true}}
	return c
}

// payoffPingBoard: a trigger of the bot's that must deal n damage to a
// creature, with only an opposing Reckoner and Brontodon to pick.
func payoffPingBoard(t *testing.T, n int, r protocol.CardView) aiseat.Input {
	t.Helper()
	pinger := creature(cardID(1), 0, "Pinger", 1, 1)
	pinger.AbilityRows = []protocol.AbilityRowView{{
		Kind: "triggered", Label: "Damage to target creature",
		Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Damage: n}}},
	}}
	brontodon := creature(cardID(3), 1, "Thrashing Brontodon", 3, 4)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(pinger, r, brontodon), withTurn(6, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "ping", Kind: "pick_target", Chooser: seatID(0).String(), Reason: "target creature",
			Source: pinger.InstanceID, PickTarget: &protocol.LegalTargetsView{Min: 1, Max: 1},
		}))
	return input(0, v,
		choiceMove(t, 0, "ping", "Boros Reckoner", map[string]any{"target": cardTarget(r.InstanceID)}),
		choiceMove(t, 0, "ping", "Thrashing Brontodon", map[string]any{"target": cardTarget(brontodon.InstanceID)}),
	)
}

// judged-3b5d134f-1664-s1 cut down: 1 damage kills neither creature, and
// at the Reckoner it also pays its controller. Off, both are worth
// nothing and the first listed is the pick.
func TestAPingThatKillsNothingSkipsADamagedPayoff(t *testing.T) {
	in := payoffPingBoard(t, 1, payingReckoner(cardID(2), 1))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Thrashing Brontodon" {
		t.Errorf("the heuristic chose %q, want the creature that pays nobody", got)
	}
	if got := chose(t, in, decide(t, damagePayoffBlind(), in)); got != "Boros Reckoner" {
		t.Errorf("with DamageFeedsPayoffs off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// Damage that kills the Reckoner is still removal, and damage protection
// prevents sets nothing off (CR 702.16e), so neither is charged.
func TestADamagedPayoffIsChargedOnlyForDamageItSurvives(t *testing.T) {
	kill := payoffPingBoard(t, 3, payingReckoner(cardID(2), 1))
	if got := chose(t, kill, decide(t, heuristic.New(), kill)); got != "Boros Reckoner" {
		t.Errorf("3 damage: the heuristic chose %q, want the creature it kills", got)
	}
	shielded := payoffPingBoard(t, 1, payingReckoner(cardID(2), 1, func(c *protocol.CardView) {
		c.Protection = []protocol.ProtectionView{{Printed: "everything", Kind: "everything"}}
	}))
	if got := chose(t, shielded, decide(t, heuristic.New(), shielded)); got != "Boros Reckoner" {
		t.Errorf("protected: the heuristic chose %q, want the first of two picks worth nothing", got)
	}
}

// A bite's damage is the biter's power: the Elf's 1 at the Reckoner is
// priced below its 1 at a creature that pays nobody.
func TestABiteThatKillsNothingIsChargedForADamagedPayoff(t *testing.T) {
	elf := creature(cardID(1), 0, "Elvish Mystic", 1, 1)
	brontodon := creature(cardID(3), 1, "Thrashing Brontodon", 3, 4)
	bf := append([]protocol.CardView{elf, payingReckoner(cardID(2), 1), brontodon}, manaLands(2, 0, 100)...)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(biteDown(true))), newSeat(1)},
		withBattlefield(bf...), withTurn(5, 0, "precombat_main"))
	moves := append(input(0, v, passMove(0)).Moves,
		biteMove(t, cardID(1), cardID(2), "Bite the Reckoner"),
		biteMove(t, cardID(1), cardID(3), "Bite the Brontodon"))
	r, b := castValue(t, heuristic.New(), v, moves, 1), castValue(t, heuristic.New(), v, moves, 2)
	if r >= b || b >= 0 {
		t.Errorf("the Reckoner is priced %.2f and the Brontodon %.2f; want the Reckoner lower and both below passing", r, b)
	}
	off := damagePayoffBlind()
	if r, b := castValue(t, off, v, moves, 1), castValue(t, off, v, moves, 2); r != b {
		t.Errorf("with DamageFeedsPayoffs off the bites are priced %.2f and %.2f; the test no longer shows the difference", r, b)
	}
}

// A copied bite's biter is not harmed: the copy bites with the 5/5, not
// with the creature that is cheapest to lose.
func TestACopiedBiteBitesWithTheStrongest(t *testing.T) {
	bite := &protocol.PurposeView{Answers: &[]string{"remove"}, Targets: &[]protocol.TargetPurposeView{{Slot: 0, Bites: true}}}
	elf := creature(cardID(1), 0, "Elvish Mystic", 1, 1)
	big := creature(cardID(2), 0, "Colossal Dreadmaw", 5, 5)
	hart := creature(cardID(3), 1, "Hart", 4, 4)
	copied := stackSpell(cardID(10), 0, "Bite Down", bite)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(elf, big, hart), withTurn(6, 0, "precombat_main"), withStack(copied),
		withChoice(copyChoice(copied.InstanceID, "Choose new target creature you control for the copy (or re-pick the same)")))
	in := input(0, v,
		choiceMove(t, 0, "copy", "Elf", map[string]any{"target": cardTarget(elf.InstanceID)}),
		choiceMove(t, 0, "copy", "Dreadmaw", map[string]any{"target": cardTarget(big.InstanceID)}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Dreadmaw" {
		t.Errorf("the heuristic chose %q, want the strongest biter", got)
	}
	off := withConfig(func(c *heuristic.Config) { c.PriceBites = false })
	if got := chose(t, in, decide(t, off, in)); got != "Elf" {
		t.Errorf("with PriceBites off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

func TestDamageFeedsPayoffsIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().DamageFeedsPayoffs || heuristic.BaselineConfig().DamageFeedsPayoffs {
		t.Error("want DamageFeedsPayoffs on in DefaultConfig and off in BaselineConfig")
	}
}
