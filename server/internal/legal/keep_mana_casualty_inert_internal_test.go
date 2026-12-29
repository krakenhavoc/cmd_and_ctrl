package legal

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #9830: Silverquill, the Disputant gives every instant and sorcery
// casualty 1, so each instant is one cast move per creature it may
// sacrifice, and each move's exclusions name a different creature. The
// keep-lock memo (#8398) and the land swap (#8427) never matched them, so
// curated table 2's wubrg-dragons seat, with 17 creatures, worked out a
// lock list (the auto-tapper's top-up planner, up to nine times) for every
// variant and stalled a declare-attackers step for minutes. A creature
// with no mana ability is nothing the payment can use, so the variants now
// share one lock list (keepLocksByInert).

// keepSilverquillOracle is Silverquill, the Disputant's oracle ID, whose
// catalog row the test binary's cards import registers.
const keepSilverquillOracle = "66deb3f3-0314-427e-9cb8-6befa365ae94"

// keepCasualtyBoard is a table where the active seat controls Silverquill,
// `creatures` vanilla creatures, three Islands, two Plains and a Treasure,
// and holds two instants.
func keepCasualtyBoard(tb testing.TB, creatures int) (*game.Game, *game.Player) {
	tb.Helper()
	g, put := memoTable(tb)
	me := g.Seats[g.Turn.ActiveSeat]
	put(me, game.Card{Name: "Silverquill, the Disputant", TypeLine: "Legendary Creature — Elder Dragon", ManaCost: "{2}{W}{B}",
		Power: 4, Toughness: 4, OracleID: keepSilverquillOracle})
	for i := range creatures {
		put(me, game.Card{Name: fmt.Sprintf("Soldier %d", i), TypeLine: "Creature — Human Soldier", Power: 2, Toughness: 2})
	}
	for range 3 {
		put(me, keepLand("Island", "Island"))
	}
	for range 2 {
		put(me, keepLand("Plains", "Plains"))
	}
	put(me, memoTreasure())
	for _, c := range []game.Card{
		keepSpell("Opt", "{U}", "Instant"),
		keepSpell("Think Twice", "{1}{U}", "Instant"),
	} {
		c.InstanceID = uuid.New()
		c.Owner, c.Controller = me.ID, me.ID
		c.KnownBy = map[uuid.UUID]bool{me.ID: true}
		me.Hand.PushTop(c)
	}
	return g, me
}

// enumerateCasualty is one enumeration with the by-name keep hook (the
// Islands are worth keeping), with or without the inert reuse, and how
// many lock lists it worked out and reused.
func enumerateCasualty(tb testing.TB, g *game.Game, seat uuid.UUID, inert bool) (moves []Move, asked, reused int) {
	tb.Helper()
	g.ReadSnapshot(func() {
		e := newEnumerator(g, seat, Options{KeepManaSources: keepByName(g)}.withDefaults())
		if e == nil {
			tb.Fatalf("no enumerator for the seat")
		}
		e.noKeepInert = !inert
		e.run()
		moves, asked, reused = e.out, e.keepAsked, e.keepInert
	})
	return moves, asked, reused
}

// The reuse changes no move and no lock list.
func TestKeepLocksCasualtyReuseLocksTheSame(t *testing.T) {
	g, me := keepCasualtyBoard(t, 8)
	with, _, reused := enumerateCasualty(t, g, me.ID, true)
	without, _, _ := enumerateCasualty(t, g, me.ID, false)
	if reused == 0 {
		t.Fatal("no lock list was reused; the test proves nothing")
	}
	if len(with) != len(without) {
		t.Fatalf("the reuse changed the move count: %d against %d", len(with), len(without))
	}
	for i := range with {
		if with[i].Label != without[i].Label {
			t.Fatalf("move %d: %q against %q", i, with[i].Label, without[i].Label)
		}
	}
	lw, lo := lockLists(t, with), lockLists(t, without)
	if !reflect.DeepEqual(lw, lo) {
		t.Fatalf("the reuse changed the locks:\nwith    %v\nwithout %v", lw, lo)
	}
	locked := false
	for _, ids := range lw {
		locked = locked || len(ids) > 0
	}
	if !locked {
		t.Fatal("no cast locked a source; the test proves nothing")
	}
}

// The lock lists one enumeration works out don't grow with the creatures
// casualty may sacrifice.
func TestKeepLocksCasualtyCostDoesNotGrowWithCreatures(t *testing.T) {
	g2, me2 := keepCasualtyBoard(t, 2)
	g16, me16 := keepCasualtyBoard(t, 16)
	_, asked2, _ := enumerateCasualty(t, g2, me2.ID, true)
	_, asked16, _ := enumerateCasualty(t, g16, me16.ID, true)
	if asked16 > asked2 {
		t.Fatalf("lock lists worked out: %d with 2 creatures, %d with 16; want no more", asked2, asked16)
	}
	_, without16, _ := enumerateCasualty(t, g16, me16.ID, false)
	if without16 < asked16+10 {
		t.Fatalf("without the reuse 16 creatures asked %d lock lists against %d; the test no longer sees the cost it bounds", without16, asked16)
	}
}

// A creature with a mana ability is a source the payment can use, so a
// variant sacrificing it is planned afresh, and so is every variant at a
// table with a mana ability that taps another permanent.
func TestKeepLocksCasualtyInertNeedsNoManaUse(t *testing.T) {
	g, me := keepCasualtyBoard(t, 2)
	elf := uuid.Nil
	g.WithWriteLock(func() {
		c := keepElf()
		c.InstanceID = uuid.New()
		c.Owner, c.Controller = me.ID, me.ID
		g.Battlefield.PushTop(c)
		elf = c.InstanceID
	})
	var soldier uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Soldier 0" {
			soldier = c.InstanceID
		}
	}
	var got [3]bool
	g.ReadSnapshot(func() {
		e := newEnumerator(g, me.ID, Options{}.withDefaults())
		none := func(ManaKeepCast, TargetCandidate) float64 { return 0 }
		got[0] = e.paymentInert(soldier, ManaKeepCast{}, none)
		got[1] = e.paymentInert(elf, ManaKeepCast{}, none)
		e.othersMana = 1
		got[2] = e.paymentInert(soldier, ManaKeepCast{}, none)
	})
	if !got[0] || got[1] || got[2] {
		t.Fatalf("inert: a vanilla creature %v, a mana Elf %v, beside a tap-another mana ability %v; want true, false, false", got[0], got[1], got[2])
	}
}

// BenchmarkKeepLocksCasualty times one enumeration with Silverquill and 17
// creatures: "inert" is #9830, "noinert" one lock list per creature.
func BenchmarkKeepLocksCasualty(b *testing.B) {
	g, me := keepCasualtyBoard(b, 17)
	for _, inert := range []bool{true, false} {
		name := "inert"
		if !inert {
			name = "noinert"
		}
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				_, _, _ = enumerateCasualty(b, g, me.ID, inert)
			}
		})
	}
}
