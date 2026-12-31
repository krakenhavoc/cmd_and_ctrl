package legal

import (
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #9915: on a board with a dear source, paymentDear first asks the
// planner's probe with every source that isn't plain set aside, and a yes
// is a plan that spends nothing dear, without the full plan's held-card
// climb. These tests
// pin that the shortcut changes no lock list and no move, that it is
// taken, and that game.UnplainManaSourcesForEffect names every source
// that is not plain.

// enumerateKeepDear is one enumeration with the keep hook, with or
// without the #9915 shortcut, and how many plans the shortcut answered.
func enumerateKeepDear(tb testing.TB, g *game.Game, seat uuid.UUID, shortcut bool) ([]Move, int) {
	tb.Helper()
	var out []Move
	taken := 0
	g.ReadSnapshot(func() {
		e := newEnumerator(g, seat, Options{KeepManaSources: keepPrice}.withDefaults())
		if e == nil {
			tb.Fatalf("no enumerator for the seat")
		}
		e.noDearAside = !shortcut
		e.run()
		out, taken = e.out, e.dearAsideTaken
	})
	return out, taken
}

// The shortcut changes no lock list and no move, at several widths (at
// per=1 an exclusion decides whether the cast is affordable, and some
// payments need the Treasure, so the probe says no and the full plan
// answers) and with each kind of dear source the planner reads: a
// Treasure, a Spirit Guide in hand, a once-each-turn row, energy. Every
// board has keepCheapBoard's Izzet Signet: with it left in, {U}{U} beside
// one Shivan Reef was paid with the Treasure while the probe said yes.
func TestKeepLocksDearAsideChangesNoMove(t *testing.T) {
	onceRow := game.Card{Name: "Rock", TypeLine: "Artifact", ManaAbilities: []game.ManaAbilityShape{{
		OncePerTurn: true, Produced: "{C}", Label: "Add {C}. Activate only once each turn.",
	}}}
	energyRow := game.Card{Name: "Aether Hub", TypeLine: "Land", ManaAbilities: []game.ManaAbilityShape{
		{TapCost: true, Produced: "{C}", Label: "{T}: Add {C}"},
		{TapCost: true, EnergyCost: 1, Produced: "{W}{U}{B}{R}{G}", Label: "{T}, Pay {E}: Add one mana of any color"},
	}}
	for _, tc := range []struct {
		name  string
		per   int
		extra []game.Card
		hand  []game.Card
	}{
		{"treasure per=1", 1, []game.Card{memoTreasure()}, nil},
		{"treasure per=2", 2, []game.Card{memoTreasure()}, nil},
		{"treasure per=4", 4, []game.Card{memoTreasure()}, nil},
		{"two treasures per=1", 1, []game.Card{memoTreasure(), memoTreasure()}, nil},
		{"spirit guide per=2", 2, nil, []game.Card{handGuide()}},
		{"once each turn per=2", 2, []game.Card{onceRow}, nil},
		{"energy land per=1", 1, []game.Card{energyRow}, nil},
	} {
		// The planner's choice between equal sources follows their IDs,
		// which keepCheapBoard mints afresh, so each case is dealt
		// several times.
		for rep := range 4 {
			t.Run(fmt.Sprintf("%s/%d", tc.name, rep), func(t *testing.T) {
				t.Parallel() // each subtest deals its own board (#10342)
				dearAsideBoard(t, tc.per, tc.extra, tc.hand)
			})
		}
	}
}

// dearAsideBoard deals one keepCheapBoard with `extra` beside it and
// `hand` in hand, and fails if the #9915 shortcut changes a lock list or
// a move there, or is never taken.
func dearAsideBoard(t *testing.T, per int, extra, hand []game.Card) {
	t.Helper()
	fresh := make([]game.Card, len(extra))
	for i, c := range extra {
		c.InstanceID = uuid.New()
		fresh[i] = c
	}
	g, me := keepCheapBoard(t, per, fresh...)
	for _, c := range hand {
		c.InstanceID = uuid.New()
		c.Owner, c.Controller = me.ID, me.ID
		me.Hand.PushTop(c)
	}
	with, taken := enumerateKeepDear(t, g, me.ID, true)
	without, _ := enumerateKeepDear(t, g, me.ID, false)
	if taken == 0 {
		t.Fatalf("the shortcut answered no plan; the test proves nothing")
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
}

// On a board with no dear source #9916's probe answers first, and this
// shortcut is never asked.
func TestKeepLocksDearAsideLeavesACheapBoardToTheCheapProbe(t *testing.T) {
	g, me := keepCheapBoard(t, 2)
	if _, taken := enumerateKeepDear(t, g, me.ID, true); taken != 0 {
		t.Fatalf("the shortcut answered %d plans on a board with no dear source", taken)
	}
}

// UnplainManaSourcesForEffect names every source
// ManaSourcesAllCheapForEffect calls dear, and the sources the ordinary
// planner doesn't plan as plain taps (keepCheapBoard's Signet), and
// nothing else, on every case TestManaSourcesAllCheapReadsEveryDearSource
// reads.
func TestUnplainManaSourcesNameDearAndCostedSources(t *testing.T) {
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
		want  []string
	}{
		{"lands, elf, signet, painland", nil, nil, []string{"Izzet Signet"}},
		{"land in hand", nil, []game.Card{keepLand("Forest", "Forest")}, []string{"Izzet Signet"}},
		{"treasure", []game.Card{memoTreasure()}, nil, []string{"Izzet Signet", "Treasure"}},
		{"sacrifice row", []game.Card{row(func(a *game.ManaAbilityShape) { a.SacrificeCost = true })}, nil, []string{"Izzet Signet", "Rock"}},
		{"used up", []game.Card{row(func(a *game.ManaAbilityShape) { a.RiderSacrificeWhenOutOf = "charge" })}, nil, []string{"Izzet Signet", "Rock"}},
		{"exile self", []game.Card{row(func(a *game.ManaAbilityShape) { a.ExileSelf = true })}, nil, []string{"Izzet Signet", "Rock"}},
		{"energy", []game.Card{row(func(a *game.ManaAbilityShape) { a.TapCost, a.EnergyCost = false, 1 })}, nil, []string{"Izzet Signet", "Rock"}},
		{"once each turn", []game.Card{row(func(a *game.ManaAbilityShape) { a.TapCost, a.OncePerTurn = false, true })}, nil, []string{"Izzet Signet", "Rock"}},
		{"taps another", []game.Card{row(func(a *game.ManaAbilityShape) { a.TapOthers = &game.TapOthersCost{Count: 1} })}, nil, []string{"Izzet Signet", "Rock"}},
		{"spirit guide in hand", nil, []game.Card{handGuide()}, []string{"Izzet Signet", "Simian Spirit Guide"}},
		{"an opponent's treasure", nil, nil, []string{"Izzet Signet"}},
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
			name := map[uuid.UUID]string{}
			for _, c := range g.Battlefield.Cards {
				name[c.InstanceID] = c.Name
			}
			for _, c := range me.Hand.Cards {
				name[c.InstanceID] = c.Name
			}
			var ids []uuid.UUID
			var cheap bool
			g.ReadSnapshot(func() {
				ids = g.UnplainManaSourcesForEffect(me.ID)
				cheap = g.ManaSourcesAllCheapForEffect(me.ID)
			})
			var got []string
			for _, id := range ids {
				got = append(got, name[id])
			}
			slices.Sort(got)
			if !slices.Equal(got, tc.want) {
				t.Fatalf("UnplainManaSourcesForEffect names %v, want %v", got, tc.want)
			}
			// A row that taps another permanent isn't dear, only not plain.
			if dear := len(tc.want) > 1 && tc.name != "taps another"; cheap == dear {
				t.Fatalf("ManaSourcesAllCheapForEffect = %v beside %v", cheap, got)
			}
		})
	}
}

// BenchmarkKeepLocksDearAside times one enumeration with the keep hook on
// a board with one Treasure: "probe" is #9915, "fullplan" the plan with
// its held-card climb for every lock group.
func BenchmarkKeepLocksDearAside(b *testing.B) {
	tr := memoTreasure()
	tr.InstanceID = uuid.New()
	g, me := keepCheapBoard(b, 3, tr)
	for _, shortcut := range []bool{true, false} {
		name := map[bool]string{true: "probe", false: "fullplan"}[shortcut]
		b.Run(fmt.Sprint(name), func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				_, _ = enumerateKeepDear(b, g, me.ID, shortcut)
			}
		})
	}
}
