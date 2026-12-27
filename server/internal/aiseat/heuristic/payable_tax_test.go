package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// payable_tax_test.go is #9114's Config.PayUnlessReadsOpenMana: a
// pay-unless counter is not cast at a caster who can pay the tax.

// wurmPierceTable is seat 1 casting Wurmcoil Engine with `open` of its
// six lands untapped and `floating` mana in its pool, the bot holding
// Spell Pierce (pay {2}) with one Island, and every opponent holding
// cards.
func wurmPierceTable(t *testing.T, open, floating int) aiseat.Input {
	t.Helper()
	wurm := creature(cardID(30), 1, "Wurmcoil Engine", 6, 6, keywords("lifelink", "deathtouch"))
	wurm.ManaCost = "{6}"
	wurm.TypeLine = "Artifact Creature — Phyrexian Wurm"
	pierce := spell(cardID(1), 0, "Spell Pierce", "{U}")
	pierce.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}, CounterUnlessPays: 2}
	item := protocol.StackItemView{ID: "item-wurm", Kind: "spell", Controller: wurm.Controller, SourceCardID: wurm.InstanceID}
	theirs := manaLands(6, 1, 200)
	for i := open; i < len(theirs); i++ {
		theirs[i].Tapped = true
	}
	caster := newSeat(1, withHandCount(4))
	for range floating {
		caster.ManaPool = append(caster.ManaPool, protocol.ManaPoolRun{Color: "C", Count: 1})
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(pierce)), caster, newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4))},
		withBattlefield(append(manaLands(1, 0, 100), theirs...)...),
		withStack(wurm), withStackItems(item),
		withTurn(5, 1, "precombat_main"),
	)
	return input(0, v, passMove(0), castMove(t, 0, pierce.InstanceID, "Pierce it", cardTarget(wurm.InstanceID)))
}

func withoutPayUnlessReadsOpenMana() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PayUnlessReadsOpenMana = false
	return heuristic.NewWithConfig(c)
}

// judged113 seed 11130105 round 18: Spell Pierce at a Treasure Cruise
// whose caster had 16 mana open. A Wurmcoil is worth the counter while
// its caster can't pay; with two mana open the caster pays, and Spell
// Pierce stays in hand.
func TestPayUnlessCounterNotCastAtACasterWhoCanPay9114(t *testing.T) {
	in := wurmPierceTable(t, 1, 0)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pierce it" {
		t.Fatalf("with the caster on one open mana the heuristic chose %q, want Spell Pierce; the test no longer shows the difference", got)
	}
	in = wurmPierceTable(t, 2, 0)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("with the caster on two open mana the heuristic chose %q, want to keep Spell Pierce", got)
	}
	if got := chose(t, in, decide(t, withoutPayUnlessReadsOpenMana(), in)); got != "Pierce it" {
		t.Errorf("with PayUnlessReadsOpenMana off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// Floating mana pays the tax too.
func TestPayUnlessCounterReadsFloatingMana9114(t *testing.T) {
	in := wurmPierceTable(t, 1, 1)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("with the caster on one open land and one floating mana the heuristic chose %q, want to keep Spell Pierce", got)
	}
}

// A hard counter is unchanged: Counterspell still answers the Wurmcoil
// whatever mana its caster has open.
func TestHardCounterIgnoresOpenMana9114(t *testing.T) {
	in := wurmPierceTable(t, 6, 0)
	pierce := &in.View.Seats[0].Hand.Cards[0]
	pierce.Name = "Counterspell"
	pierce.ManaCost = "{U}"
	pierce.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pierce it" {
		t.Errorf("a hard counter at a Wurmcoil whose caster has six open chose %q, want the counter", got)
	}
}
