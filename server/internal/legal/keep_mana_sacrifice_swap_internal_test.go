package legal

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #8427: Harrow ("As an additional cost to cast this spell, sacrifice a
// land") is one cast move per land it may sacrifice, and each move's
// exclusions name a different land, so the pass's keepLocks memo
// (#8398) never matched and a ramp deck's lands were one lock list
// apiece in every priority window. Interchangeable lands now share one
// (keepLocksBySwap). These tests pin that the lock lists name the same
// kinds of land as before, and that their cost no longer grows with the
// number of interchangeable lands.

// keepHarrowOracle is Harrow's oracle ID, whose catalog row the test
// binary's cards import registers.
const keepHarrowOracle = "705509e9-a034-4a5a-9c65-66f58748b8a2"

// keepHarrowBoard is a table with `forests` Forests, two Islands and a
// Llanowar Elves under the active seat, and Harrow and a Counterspell in
// its hand.
func keepHarrowBoard(tb testing.TB, forests int) (*game.Game, *game.Player) {
	tb.Helper()
	g, put := memoTable(tb)
	me := g.Seats[g.Turn.ActiveSeat]
	for range forests {
		put(me, keepLand("Forest", "Forest"))
	}
	put(me, keepLand("Island", "Island"))
	put(me, keepLand("Island", "Island"))
	put(me, keepElf())
	for _, c := range []game.Card{
		{Name: "Harrow", TypeLine: "Instant", ManaCost: "{2}{G}", OracleID: keepHarrowOracle},
		keepSpell("Counterspell", "{U}{U}", "Instant"),
	} {
		c.InstanceID = uuid.New()
		c.Owner, c.Controller = me.ID, me.ID
		c.KnownBy = map[uuid.UUID]bool{me.ID: true}
		me.Hand.PushTop(c)
	}
	return g, me
}

// keepByName prices a source by its name alone, as a policy does that
// reads the card and not its identity: the Islands pay the held
// Counterspell, the Elves are worth a little, a Forest less.
func keepByName(g *game.Game) ManaKeepOrder {
	price := map[string]float64{"Island": 2, "Llanowar Elves": 1, "Forest": 0.5}
	return func(_ ManaKeepCast, c TargetCandidate) float64 {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == c.ID {
				return price[g.Battlefield.Cards[i].Name]
			}
		}
		return 0
	}
}

// enumerateHarrow is one enumeration with the by-name keep hook, with or
// without the swap, and how many lock lists it worked out and derived.
func enumerateHarrow(tb testing.TB, g *game.Game, seat uuid.UUID, swap bool) (moves []Move, asked, swapped int) {
	tb.Helper()
	g.ReadSnapshot(func() {
		e := newEnumerator(g, seat, Options{KeepManaSources: keepByName(g)}.withDefaults())
		if e == nil {
			tb.Fatalf("no enumerator for the seat")
		}
		e.noKeepSwap = !swap
		e.run()
		moves, asked, swapped = e.out, e.keepAsked, e.keepSwapped
	})
	return moves, asked, swapped
}

// harrowLocks is every Harrow move as its label and the names of the
// lands it locks, sorted, so two runs that lock different copies of the
// same land compare equal.
func harrowLocks(tb testing.TB, g *game.Game, moves []Move) []string {
	tb.Helper()
	name := map[string]string{}
	for _, c := range g.Battlefield.Cards {
		name[c.InstanceID.String()] = c.Name
	}
	var out []string
	locked := lockLists(tb, moves)
	for k, ids := range locked {
		if !strings.Contains(k, "Cast Harrow") {
			continue
		}
		names := make([]string, 0, len(ids))
		for _, id := range ids {
			names = append(names, name[id])
		}
		slices.Sort(names)
		_, label, _ := strings.Cut(k, " ")
		out = append(out, label+" locks "+strings.Join(names, ","))
	}
	slices.Sort(out)
	return out
}

// The swap locks the same kinds of land on every Harrow move, and every
// other move is the same.
func TestKeepLocksSacrificeSwapLocksTheSameLands(t *testing.T) {
	for _, forests := range []int{1, 4, 12} {
		t.Run(fmt.Sprintf("forests=%d", forests), func(t *testing.T) {
			g, me := keepHarrowBoard(t, forests)
			with, _, swapped := enumerateHarrow(t, g, me.ID, true)
			without, _, _ := enumerateHarrow(t, g, me.ID, false)
			hw, ho := harrowLocks(t, g, with), harrowLocks(t, g, without)
			// One move per land, up to the cap on sacrifice choices.
			if len(hw) < min(forests+2, 12) {
				t.Fatalf("want one Harrow move per land (%d, at most 12), got %d: %v", forests+2, len(hw), hw)
			}
			if !strings.Contains(strings.Join(hw, "\n"), "Island") {
				t.Fatalf("no Harrow move locked an Island; the test proves nothing: %v", hw)
			}
			if swapped == 0 {
				t.Fatalf("no lock list was derived; the test proves nothing")
			}
			if !reflect.DeepEqual(hw, ho) {
				t.Fatalf("the swap changed the locks:\nwith    %v\nwithout %v", hw, ho)
			}
			if lw, lo := len(with), len(without); lw != lo {
				t.Fatalf("the swap changed the move count: %d against %d", lw, lo)
			}
			for i := range with {
				if with[i].Label != without[i].Label {
					t.Fatalf("move %d: %q against %q", i, with[i].Label, without[i].Label)
				}
			}
		})
	}
}

// The lock lists one enumeration works out for Harrow do not grow with
// the number of interchangeable Forests it may sacrifice: one per kind
// of land, however many of each.
func TestKeepLocksSacrificeCostDoesNotGrowWithLands(t *testing.T) {
	g4, me4 := keepHarrowBoard(t, 4)
	g20, me20 := keepHarrowBoard(t, 20)
	_, asked4, _ := enumerateHarrow(t, g4, me4.ID, true)
	_, asked20, swapped20 := enumerateHarrow(t, g20, me20.ID, true)
	if asked20 > asked4 {
		t.Fatalf("lock lists worked out: %d with 4 Forests, %d with 20; want no more", asked4, asked20)
	}
	_, unswapped20, _ := enumerateHarrow(t, g20, me20.ID, false)
	if unswapped20 < asked20+10 {
		t.Fatalf("without the swap 20 Forests asked %d lock lists against %d; the test no longer sees the cost it bounds", unswapped20, asked20)
	}
	if swapped20 < 10 {
		t.Fatalf("derived %d lock lists with 20 Forests (12 Harrow moves); want at least 10", swapped20)
	}
}

// A land that is not interchangeable with the others (tapped, a
// counter on it, an Aura on it) is planned afresh.
func TestKeepLocksSacrificeSwapNeedsTheSameState(t *testing.T) {
	g, me := keepHarrowBoard(t, 3)
	var forests []*game.Card
	for i := range g.Battlefield.Cards {
		if c := &g.Battlefield.Cards[i]; c.Controller == me.ID && c.Name == "Forest" {
			forests = append(forests, c)
		}
	}
	forests[1].Counters = map[string]int{"lore": 1}
	aura := game.Card{Name: "Wild Growth", TypeLine: "Enchantment — Aura", InstanceID: uuid.New(), Owner: me.ID, Controller: me.ID}
	aura.AttachedTo = game.TargetRef{Kind: game.TargetCard, ID: forests[2].InstanceID}
	g.Battlefield.Cards = append(g.Battlefield.Cards, aura)
	var ok [3]bool
	g.ReadSnapshot(func() {
		e := newEnumerator(g, me.ID, Options{}.withDefaults())
		f := []uuid.UUID{}
		for i := range g.Battlefield.Cards {
			if c := &g.Battlefield.Cards[i]; c.Controller == me.ID && c.Name == "Forest" {
				f = append(f, c.InstanceID)
			}
		}
		ok[0] = e.interchangeableLands(f[0], f[1])
		ok[1] = e.interchangeableLands(f[0], f[2])
		g.Battlefield.Cards[slices.IndexFunc(g.Battlefield.Cards, func(c game.Card) bool { return c.InstanceID == f[1] })].Counters = nil
		ok[2] = e.interchangeableLands(f[0], f[1])
	})
	if ok[0] || ok[1] || !ok[2] {
		t.Fatalf("interchangeable: with a counter %v, with an Aura %v, the counter gone %v; want false, false, true", ok[0], ok[1], ok[2])
	}
}

// BenchmarkKeepLocksSacrifice times one enumeration with Harrow and 25
// Forests: "swap" is #8427, "noswap" one lock list per land before it.
func BenchmarkKeepLocksSacrifice(b *testing.B) {
	g, me := keepHarrowBoard(b, 25)
	for _, swap := range []bool{true, false} {
		name := "swap"
		if !swap {
			name = "noswap"
		}
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				_, _, _ = enumerateHarrow(b, g, me.ID, swap)
			}
		})
	}
}
