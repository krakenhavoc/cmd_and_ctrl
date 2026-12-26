package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// flash_release_entry_counters_test.go — #8455:
// Config.FlashReleaseReadsEntryCounters (flash_block_release.go's
// heldCastBody). An opponent's attack reads a held flash creature at the
// size its cast's X buys.

// wanShiTongWithCounters is Wan Shi Tong, Librarian as the wire shows it
// once EntersTriggerXCounters is declared: a 1/1 whose enters trigger puts
// X +1/+1 counters on it.
func wanShiTongWithCounters() protocol.CardView {
	c := wanShiTong(true)
	c.Purpose.EntryCounters = &[]protocol.EntryCounterView{{Kind: "+1/+1", AmountIsX: true}}
	return c
}

// Seed 17300000, turn 12: azorius-counters at 15 life with 8 lands open
// and Wan Shi Tong in hand. Five creatures attacked it (Shark 3/3 flier,
// Elephant 3/3, Stella Lee 2/4, Harmonic Prodigy 2/4, Crackling
// Spellslinger 2/2): 12 damage, not lethal. Read as a 1/1, Wan Shi Tong
// could kill none and survive none, so it was held, and the bot died.
// At X=8 it is a 9/9 flier that kills any one of them and lives.
func wanShiTongAttackTable(t *testing.T) aiseat.Input {
	t.Helper()
	v := newView([]protocol.PlayerView{newSeat(0, withHand(wanShiTongWithCounters())), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append(islands(10),
			creature(cardID(61), 2, "Shark", 3, 3, attacking(0), keywords("flying")),
			creature(cardID(62), 2, "Elephant", 3, 3, attacking(0)),
			creature(cardID(63), 2, "Stella Lee", 2, 4, attacking(0)),
			creature(cardID(64), 2, "Harmonic Prodigy", 2, 4, attacking(0)),
			creature(cardID(65), 2, "Crackling Spellslinger", 2, 2, attacking(0)),
		)...),
		withTurn(12, 2, "declare_attackers"))
	v.Seats[0].Life = 15
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), castWanShiTong(t, 8))
}

func TestHeldWanShiTongBlocksAtItsX(t *testing.T) {
	in := wanShiTongAttackTable(t)
	off := heuristic.DefaultConfig()
	off.FlashReleaseReadsEntryCounters = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "Pass priority" {
		t.Fatalf("with the switch off the heuristic chose %q: the test shows nothing", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != in.Moves[1].Label {
		t.Errorf("a 9/9 flash blocker against five attackers: the heuristic chose %q (%s), want to cast it", got, d.Reason)
	}
}

// The release still reads the printed size of a card with no entry
// counters: the Wan Shi Tong of #8004's test, undeclared, stays held.
func TestHeldWanShiTongWithoutCountersStaysHeld(t *testing.T) {
	in := wanShiTongAttackTable(t)
	c := wanShiTong(true)
	in.View.Seats[0].Hand.Cards[0] = c
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("a 1/1 that blocks nothing worth blocking: the heuristic chose %q, want to hold", got)
	}
}

func TestFlashReleaseReadsEntryCountersIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().FlashReleaseReadsEntryCounters {
		t.Error("DefaultConfig reads a held flash creature at its printed size")
	}
	if heuristic.BaselineConfig().FlashReleaseReadsEntryCounters {
		t.Error("BaselineConfig reads the held cast's entry counters; want it off")
	}
}

// The cast price reads the declared counters too (PriceEntryCounters):
// at X=8 the 9/9 is worth more than the 1/1 the undeclared card was.
func TestWanShiTongCastPriceSeesItsCounters(t *testing.T) {
	price := func(c protocol.CardView) float64 {
		v := newView([]protocol.PlayerView{newSeat(0, withHand(c)), newSeat(1), newSeat(2), newSeat(3)},
			withBattlefield(islands(10)...), withTurn(9, 0, "precombat_main"))
		v.Turn.PriorityHolder = 0
		in := input(0, v, passMove(0), castWanShiTong(t, 8))
		return rankValue(t, heuristic.New(), in, in.Moves[1].Label)
	}
	with, without := price(wanShiTongWithCounters()), price(wanShiTong(true))
	t.Logf("X=8: with counters %.2f, without %.2f", with, without)
	if with <= without {
		t.Errorf("X=8 with its counters is priced %.2f, not above the 1/1's %.2f", with, without)
	}
}
