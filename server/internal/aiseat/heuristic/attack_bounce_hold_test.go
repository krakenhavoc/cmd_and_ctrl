package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attackBounceHoldTable is the bot (seat 0) in its own main phase at
// `life`, four lands untapped, with Aetherize and a 4/4 for four in hand,
// and seat 1 with three untapped 4/4s.
func attackBounceHoldTable(t *testing.T, life int) aiseat.Input {
	t.Helper()
	cards := manaLands(4, 0, 100)
	for i := range 3 {
		cards = append(cards, creature(cardID(10+i), 1, "Ogre", 4, 4))
	}
	body := creature(cardID(2), 0, "Troll", 4, 4)
	body.ManaCost = "{3}{R}"
	bounce := aetherize(cardID(1))
	bounce.ManaCost = "{3}{R}" // the test's lands are Mountains
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, withHand(bounce, body), withLife(life)),
			newSeat(1, withHandCount(3)), newSeat(2, withHandCount(3)),
		},
		withBattlefield(cards...), withTurn(9, 0, "precombat_main"),
	)
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), castMove(t, 0, cardID(1), "Cast Aetherize"), castMove(t, 0, cardID(2), "Cast Troll"))
}

// #6770 (Config.HoldAttackBounce): at 10 life against three 4/4s, the bot
// tapped out for a 4/4 with Aetherize in hand, the one card that answers
// the attack that kills it. It keeps Aetherize's mana open instead.
func TestAetherizeIsHeldAgainstALethalAttack(t *testing.T) {
	in := attackBounceHoldTable(t, 10)
	off := heuristic.DefaultConfig()
	off.HoldAttackBounce = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "Cast Troll" {
		t.Fatalf("without the hold the heuristic chose %q: the test shows nothing", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" || !strings.Contains(d.Reason, "Aetherize") {
		t.Errorf("chose %q (%q), want Aetherize's mana held up", got, d.Reason)
	}
}

// At 30 life the same board cannot kill the bot: the 4/4 is cast.
func TestAetherizeIsNoHoldWithoutALethalAttack(t *testing.T) {
	in := attackBounceHoldTable(t, 30)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Troll" {
		t.Errorf("chose %q at 30 life, want the 4/4 cast", got)
	}
}

func TestHoldAttackBounceIsOffInBaselineConfig(t *testing.T) {
	if heuristic.BaselineConfig().HoldAttackBounce || !heuristic.DefaultConfig().HoldAttackBounce {
		t.Error("HoldAttackBounce: want on in DefaultConfig and off in BaselineConfig")
	}
}

// attackBounceTokenTable is attackBounceHoldTable's bot at 30 life with
// seat 1 on twelve 1/1 tokens instead of the 4/4s: an attack the bot
// survives, of a board Aetherize ends whoever it attacks.
func attackBounceTokenTable(t *testing.T) aiseat.Input {
	t.Helper()
	cards := manaLands(4, 0, 100)
	for i := range 12 {
		cards = append(cards, tokenOf(creature(cardID(10+i), 1, "Soldier", 1, 1)))
	}
	body := creature(cardID(2), 0, "Troll", 4, 4)
	body.ManaCost = "{3}{R}"
	bounce := aetherize(cardID(1))
	bounce.ManaCost = "{3}{R}"
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, withHand(bounce, body), withLife(30)),
			newSeat(1, withHandCount(3)), newSeat(2, withHandCount(3)),
		},
		withBattlefield(cards...), withTurn(9, 0, "precombat_main"),
	)
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), castMove(t, 0, cardID(1), "Cast Aetherize"), castMove(t, 0, cardID(2), "Cast Troll"))
}

// #6770 (Config.AttackBounceSweepsBoard, judged-ff35719f-804-s2): twelve
// tokens cannot kill the bot at 30 life, but Aetherize returns every one
// of them when they attack, whoever they attack, and a returned token is
// gone. Its mana is kept open over the 4/4.
func TestAetherizeIsHeldAgainstAWideTokenBoard(t *testing.T) {
	in := attackBounceTokenTable(t)
	off := heuristic.DefaultConfig()
	off.AttackBounceSweepsBoard = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "Cast Troll" {
		t.Fatalf("without the switch the heuristic chose %q: the test shows nothing", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" || !strings.Contains(d.Reason, "Aetherize") {
		t.Errorf("chose %q (%q), want Aetherize's mana held up", got, d.Reason)
	}
}

func TestAttackBounceSweepsBoardIsOffInBaselineConfig(t *testing.T) {
	if heuristic.BaselineConfig().AttackBounceSweepsBoard || !heuristic.DefaultConfig().AttackBounceSweepsBoard {
		t.Error("AttackBounceSweepsBoard: want on in DefaultConfig and off in BaselineConfig")
	}
}
