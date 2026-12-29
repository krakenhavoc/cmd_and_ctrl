package legal

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #9916: paymentDear counts the dear sources of a payment's plan, and on a
// board with none that count is 0 for every plan, so it asks the
// planner's probe instead of the full plan with its held-card climb. These
// tests pin that the shortcut changes no lock list and no move, and that it
// is taken only where no source could be dear.

// keepCheapBoard is keepWideBoard without its Treasures: `per` each of
// five basics, mana Elves, Signets and painlands, and the same hand of
// casts, so every payment's plan is taps and life alone. extra goes onto
// the battlefield beside them.
func keepCheapBoard(tb testing.TB, per int, extra ...game.Card) (*game.Game, *game.Player) {
	tb.Helper()
	g, put := memoTable(tb)
	me := g.Seats[g.Turn.ActiveSeat]
	for i := range per {
		put(me, keepLand("Forest", "Forest"))
		put(me, keepLand("Island", "Island"))
		put(me, keepLand("Mountain", "Mountain"))
		put(me, keepLand("Swamp", "Swamp"))
		put(me, keepLand("Plains", "Plains"))
		put(me, keepElf())
		put(me, keepSignet())
		put(me, keepPainland())
		put(me, memoSquirrel())
		put(g.Seats[(g.Turn.ActiveSeat+1+i%3)%4], memoSquirrel())
	}
	for _, c := range extra {
		put(me, c)
	}
	for _, c := range []game.Card{
		keepSpell("Grizzly Bears", "{1}{G}", "Creature — Bear"),
		keepSpell("Counterspell", "{U}{U}", "Instant"),
		keepSpell("Fireball", "{X}{R}", "Sorcery"),
		keepSpell("Mind Stone", "{2}", "Artifact"),
		keepSpell("Prismatic Strands", "{2}{W}{W}", "Instant"),
		keepSpell("Kokusho", "{5}{B}{B}", "Legendary Creature — Dragon Spirit"),
		keepSpell("Expansion", "{U/R}{U/R}", "Instant"),
		keepSpell("Ulamog", "{10}", "Legendary Creature — Eldrazi"),
		keepLand("Forest", "Forest"),
	} {
		c.InstanceID = uuid.New()
		c.Owner, c.Controller = me.ID, me.ID
		c.KnownBy = map[uuid.UUID]bool{me.ID: true}
		me.Hand.PushTop(c)
	}
	return g, me
}

// enumerateKeepCheap is one enumeration with the keep hook, with or
// without the #9916 shortcut, and whether the pass took it.
func enumerateKeepCheap(tb testing.TB, g *game.Game, seat uuid.UUID, shortcut bool) ([]Move, bool) {
	tb.Helper()
	var out []Move
	took := false
	g.ReadSnapshot(func() {
		e := newEnumerator(g, seat, Options{KeepManaSources: keepPrice}.withDefaults())
		if e == nil {
			tb.Fatalf("no enumerator for the seat")
		}
		e.noCheapMana = !shortcut
		e.run()
		out, took = e.out, e.cheapMana == 1
	})
	return out, took
}

func handGuide() game.Card {
	return game.Card{Name: "Simian Spirit Guide", TypeLine: "Creature — Ape Spirit", ManaCost: "{2}{R}",
		ManaAbilities: []game.ManaAbilityShape{{
			Zones: []game.ZoneKind{game.ZoneHand}, ExileSelf: true, Produced: "{R}",
			Label: "Exile this card from your hand: Add {R}",
		}}}
}

// The shortcut changes no lock list and no move: on boards with no dear
// source, where it is taken, at several widths (at per=1 each exclusion
// decides whether the cast is affordable), and on boards with one, where
// it is not.
func TestKeepLocksCheapShortcutChangesNoMove(t *testing.T) {
	treasure := memoTreasure()
	for _, tc := range []struct {
		name  string
		per   int
		extra []game.Card
		takes bool
	}{
		{"cheap per=1", 1, nil, true},
		{"cheap per=2", 2, nil, true},
		{"cheap per=4", 4, nil, true},
		{"treasure", 2, []game.Card{treasure}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, me := keepCheapBoard(t, tc.per, tc.extra...)
			with, took := enumerateKeepCheap(t, g, me.ID, true)
			without, _ := enumerateKeepCheap(t, g, me.ID, false)
			if took != tc.takes {
				t.Fatalf("shortcut taken = %v, want %v", took, tc.takes)
			}
			lw, lo := lockLists(t, with), lockLists(t, without)
			locked := 0
			for _, l := range lw {
				locked += len(l)
			}
			if len(lw) == 0 || locked == 0 {
				t.Fatalf("no cast locked anything; the test proves nothing (%v)", lw)
			}
			if !reflect.DeepEqual(lw, lo) {
				t.Fatalf("the shortcut changed the locks:\nwith    %v\nwithout %v", lw, lo)
			}
			if !reflect.DeepEqual(with, without) {
				t.Fatalf("the shortcut changed the moves:\nwith    %v\nwithout %v", moveLabels(with), moveLabels(without))
			}
		})
	}
}

// Every source paymentDear counts keeps the full plan: a sacrifice, a
// source used up by its last counter, an exile, energy, a free
// once-each-turn row, a card that pays from the hand, and a borrowed row
// it does not read. A land in hand, a painland's life and a Signet's mana
// cost are not dear.
func TestManaSourcesAllCheapReadsEveryDearSource(t *testing.T) {
	tap := game.ManaAbilityShape{TapCost: true, Produced: "{C}", Label: "{T}: Add {C}"}
	row := func(mod func(*game.ManaAbilityShape)) game.Card {
		ab := tap
		mod(&ab)
		return game.Card{Name: "Rock", TypeLine: "Artifact", ManaAbilities: []game.ManaAbilityShape{ab}}
	}
	for _, tc := range []struct {
		name  string
		board []game.Card
		hand  []game.Card
		cheap bool
	}{
		{"lands, elf, signet, painland", nil, nil, true},
		{"land in hand", nil, []game.Card{keepLand("Forest", "Forest")}, true},
		{"treasure", []game.Card{memoTreasure()}, nil, false},
		{"sacrifice row", []game.Card{row(func(a *game.ManaAbilityShape) { a.SacrificeCost = true })}, nil, false},
		{"used up", []game.Card{row(func(a *game.ManaAbilityShape) { a.RiderSacrificeWhenOutOf = "charge" })}, nil, false},
		{"exile self", []game.Card{row(func(a *game.ManaAbilityShape) { a.ExileSelf = true })}, nil, false},
		{"energy", []game.Card{row(func(a *game.ManaAbilityShape) { a.TapCost, a.EnergyCost = false, 1 })}, nil, false},
		{"once each turn", []game.Card{row(func(a *game.ManaAbilityShape) { a.TapCost, a.OncePerTurn = false, true })}, nil, false},
		{"spirit guide in hand", nil, []game.Card{handGuide()}, false},
		{"an opponent's treasure", nil, nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, me := keepCheapBoard(t, 1, tc.board...)
			if tc.name == "an opponent's treasure" {
				opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
				c := memoTreasure()
				c.InstanceID = uuid.New()
				c.Owner, c.Controller = opp.ID, opp.ID
				g.Battlefield.Cards = append(g.Battlefield.Cards, c)
			}
			for _, c := range tc.hand {
				c.InstanceID = uuid.New()
				c.Owner, c.Controller = me.ID, me.ID
				me.Hand.PushTop(c)
			}
			var got bool
			g.ReadSnapshot(func() { got = g.ManaSourcesAllCheapForEffect(me.ID) })
			if got != tc.cheap {
				t.Fatalf("ManaSourcesAllCheapForEffect = %v, want %v", got, tc.cheap)
			}
		})
	}
}

// BenchmarkKeepLocksCheap times one enumeration with the keep hook on a
// board with no dear source: "probe" is #9916, "fullplan" the plan with
// its held-card climb before it.
func BenchmarkKeepLocksCheap(b *testing.B) {
	g, me := keepCheapBoard(b, 3)
	for _, shortcut := range []bool{true, false} {
		name := map[bool]string{true: "probe", false: "fullplan"}[shortcut]
		b.Run(fmt.Sprint(name), func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				_, _ = enumerateKeepCheap(b, g, me.ID, shortcut)
			}
		})
	}
}
