package legal

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #6736: on a token-heavy board the enumeration gathered every mana
// source the seat controls once for each activated ability it priced,
// abilities × sources work per seat per view: 180 permanents stalled the
// precon table at seed 20008. The enumeration now gathers each seat's
// sources once per pass (game.ManaSourceMemo) and reuses them across
// every payment probe.

// The printed tokens, inline: this package cannot import the catalog
// (cards/effects imports legal), and the shapes are what the catalog
// registers for them.
func memoTreasure() game.Card {
	return game.Card{Name: "Treasure", TypeLine: "Token Artifact — Treasure", ManaAbilities: []game.ManaAbilityShape{{
		TapCost: true, SacrificeCost: true, Produced: "{W|U|B|R|G}", Label: "{T}, Sacrifice: Add one mana of any color",
	}}}
}

func memoFood() game.Card {
	return game.Card{Name: "Food", TypeLine: "Token Artifact — Food", ActivatedAbilities: []game.ActivatedAbilityShape{{
		Label:  "{2}, {T}, Sacrifice this artifact: You gain 3 life",
		Cost:   game.AbilityCost{Tap: true, SacrificeSelf: true, Mana: "{2}"},
		Effect: func(*game.Game, *game.StackItem) error { return nil },
	}}}
}

func memoClue() game.Card {
	return game.Card{Name: "Clue", TypeLine: "Token Artifact — Clue", ActivatedAbilities: []game.ActivatedAbilityShape{{
		Label:  "{2}, Sacrifice this artifact: Draw a card",
		Cost:   game.AbilityCost{SacrificeSelf: true, Mana: "{2}"},
		Effect: func(*game.Game, *game.StackItem) error { return nil },
	}}}
}

// memoWorkshop is a land that taps for mana and has a {T} ability that
// costs mana: its own mana may not pay for it (the probe excludes it).
func memoWorkshop() game.Card {
	return game.Card{
		Name: "Workshop", TypeLine: "Land",
		ManaAbilities: []game.ManaAbilityShape{{TapCost: true, Produced: "{C}", Label: "{T}: Add {C}"}},
		ActivatedAbilities: []game.ActivatedAbilityShape{{
			Label:  "{1}, {T}: Do nothing",
			Cost:   game.AbilityCost{Tap: true, Mana: "{1}"},
			Effect: func(*game.Game, *game.StackItem) error { return nil },
		}},
	}
}

// memoCrackedTreasure is a Treasure with "{1}, Sacrifice this: do
// nothing" as well: its own mana may not pay for the sacrifice.
func memoCrackedTreasure() game.Card {
	c := memoTreasure()
	c.ActivatedAbilities = []game.ActivatedAbilityShape{{
		Label:  "{1}, Sacrifice this artifact: Do nothing",
		Cost:   game.AbilityCost{SacrificeSelf: true, Mana: "{1}"},
		Effect: func(*game.Game, *game.StackItem) error { return nil },
	}}
	return c
}

func memoForest() game.Card { return game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"} }

func memoSquirrel() game.Card {
	return game.Card{Name: "Squirrel", TypeLine: "Token Creature — Squirrel", Power: 1, Toughness: 1, Colors: []string{"G"}}
}

// memoTable is a started four-seat table parked in seat 0's precombat
// main phase with empty hands, and a function that puts a card onto the
// battlefield under a seat.
func memoTable(tb testing.TB) (*game.Game, func(*game.Player, game.Card) uuid.UUID) {
	tb.Helper()
	g := game.NewGame()
	for i := range 4 {
		deck := []game.Card{game.NewCommander(fmt.Sprintf("Commander %d", i), uuid.Nil)}
		for j := range 20 {
			deck = append(deck, game.NewCard(fmt.Sprintf("Filler %d-%d", i, j), uuid.Nil))
		}
		if _, err := g.AddPlayer(fmt.Sprintf("Seat%d", i), deck); err != nil {
			tb.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(6736, 1))); err != nil {
		tb.Fatalf("Start: %v", err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			tb.Fatalf("KeepHand: %v", err)
		}
	}
	for i := 0; g.Turn.Step != game.StepPrecombatMain; i++ {
		if i > 40 {
			tb.Fatalf("never reached the main phase (at %s)", g.Turn.Step)
		}
		if _, err := g.AdvanceStep(); err != nil {
			tb.Fatalf("AdvanceStep: %v", err)
		}
	}
	for _, p := range g.Seats {
		p.Hand.Cards = nil
	}
	put := func(p *game.Player, c game.Card) uuid.UUID {
		c.InstanceID = uuid.New()
		c.Owner, c.Controller = p.ID, p.ID
		c.KnownBy = make(map[uuid.UUID]bool, len(g.Seats))
		for _, s := range g.Seats {
			c.KnownBy[s.ID] = true
		}
		g.Battlefield.PushTop(c)
		return c.InstanceID
	}
	return g, put
}

// memoTokenBoard is #6736's board: perKind each of Forest, Treasure,
// Food, Clue and Squirrel for the active seat, and perKind Squirrels
// spread over the other three. perKind 34 is 204 permanents.
func memoTokenBoard(tb testing.TB, perKind int) (*game.Game, *game.Player) {
	tb.Helper()
	g, put := memoTable(tb)
	me := g.Seats[g.Turn.ActiveSeat]
	for i := range perKind {
		put(me, memoForest())
		put(me, memoTreasure())
		put(me, memoFood())
		put(me, memoClue())
		put(me, memoSquirrel())
		put(g.Seats[(g.Turn.ActiveSeat+1+i%3)%4], memoSquirrel())
	}
	return g, me
}

// enumerateWithMemo runs one reported enumeration. memo false runs it
// with a memo bound to no game, which memoFor never answers from: the
// enumeration as it was before #6736.
func enumerateWithMemo(tb testing.TB, g *game.Game, seat uuid.UUID, memo bool) ([]Move, *game.ManaSourceMemo) {
	tb.Helper()
	var (
		out []Move
		e   *enumerator
	)
	g.ReadSnapshot(func() {
		e = newEnumerator(g, seat, Options{}.withDefaults())
		if e == nil {
			tb.Fatalf("no enumerator for the seat")
		}
		if !memo {
			e.sources = game.NewManaSourceMemo(nil)
		}
		e.report = true
		e.run()
		e.controlledTurnMoves()
		out = e.out
	})
	return out, e.sources
}

// The memo changes no move: on the token board, and on the small boards
// where each exclusion decides whether an ability is payable.
func TestManaSourceMemoOffersTheSameMoves(t *testing.T) {
	boards := map[string]func(*testing.T) (*game.Game, *game.Player){
		"token board": func(t *testing.T) (*game.Game, *game.Player) { return memoTokenBoard(t, 6) },
		"food and clue": func(t *testing.T) (*game.Game, *game.Player) {
			g, put := memoTable(t)
			me := g.Seats[g.Turn.ActiveSeat]
			put(me, memoTreasure())
			put(me, memoFood())
			put(me, memoForest())
			put(me, memoClue())
			return g, me
		},
		// A Treasure that also sacrifices itself for a {1} ability may
		// not pay that {1} with its own mana; a second Treasure may.
		"sacrificed source excluded": func(t *testing.T) (*game.Game, *game.Player) {
			g, put := memoTable(t)
			me := g.Seats[g.Turn.ActiveSeat]
			put(me, memoCrackedTreasure())
			put(me, memoCrackedTreasure())
			return g, me
		},
		// The Workshop's own {C} may not pay its {1}, {T}.
		"tap source excluded": func(t *testing.T) (*game.Game, *game.Player) {
			g, put := memoTable(t)
			me := g.Seats[g.Turn.ActiveSeat]
			put(me, memoWorkshop())
			put(me, memoWorkshop())
			return g, me
		},
	}
	for name, build := range boards {
		t.Run(name, func(t *testing.T) {
			g, me := build(t)
			with, memo := enumerateWithMemo(t, g, me.ID, true)
			without, _ := enumerateWithMemo(t, g, me.ID, false)
			if !reflect.DeepEqual(with, without) {
				t.Fatalf("the memo changed the moves:\nwith    %d %v\nwithout %d %v", len(with), moveLabels(with), len(without), moveLabels(without))
			}
			if memo == nil || memo.Gathers == 0 {
				t.Fatalf("the enumeration never used the memo (%+v)", memo)
			}
		})
	}
}

// The exclusions still decide payability through the memo: the cases
// TestManaSourceMemoOffersTheSameMoves compares, asserted outright.
func TestManaSourceMemoKeepsEachProbesExclusions(t *testing.T) {
	g, put := memoTable(t)
	me := g.Seats[g.Turn.ActiveSeat]
	put(me, memoTreasure())
	food := put(me, memoFood())
	put(me, memoForest())
	clue := put(me, memoClue())
	moves, _ := enumerateWithMemo(t, g, me.ID, true)
	if n := countActivations(moves, food); n != 1 {
		t.Errorf("the Food was offered %d times, want 1 (Forest + Treasure pay {2})", n)
	}
	if n := countActivations(moves, clue); n != 1 {
		t.Errorf("the Clue was offered %d times, want 1 (Forest + Treasure pay {2})", n)
	}

	g2, put2 := memoTable(t)
	me2 := g2.Seats[g2.Turn.ActiveSeat]
	w1 := put2(me2, memoWorkshop())
	moves2, _ := enumerateWithMemo(t, g2, me2.ID, true)
	if n := countActivations(moves2, w1); n != 0 {
		t.Errorf("a lone Workshop was offered its {1}, {T} %d times: it cannot pay with its own {C}", n)
	}
	w2 := put2(me2, memoWorkshop())
	moves2, _ = enumerateWithMemo(t, g2, me2.ID, true)
	if countActivations(moves2, w1) != 1 || countActivations(moves2, w2) != 1 {
		t.Errorf("two Workshops pay each other's {1}: got %d and %d moves, want 1 and 1",
			countActivations(moves2, w1), countActivations(moves2, w2))
	}
}

// The bound: one enumeration on a 200-permanent board gathers the seat's
// sources a constant number of times (one per costed switch and trigger
// switch at most), however many abilities it prices.
func TestManaSourceMemoGathersOncePerPass(t *testing.T) {
	g, me := memoTokenBoard(t, 34)
	moves, memo := enumerateWithMemo(t, g, me.ID, true)
	if memo.Gathers > 4 {
		t.Errorf("%d gathers in one enumeration, want at most 4 (the key's four combinations)", memo.Gathers)
	}
	// 34 Foods and 34 Clues are priced, each at least once.
	if memo.Hits < 60 {
		t.Errorf("%d probes answered from the memo, want one per Food and Clue (68)", memo.Hits)
	}
	if got := countKind(moves, KindActivate); got < 68 {
		t.Errorf("%d activations offered, want every Food and Clue (68)", got)
	}
}

func countActivations(moves []Move, source uuid.UUID) int {
	n := 0
	for _, m := range moves {
		if m.Source == source && m.Kind == KindActivate {
			n++
		}
	}
	return n
}

func countKind(moves []Move, kind Kind) int {
	n := 0
	for _, m := range moves {
		if m.Kind == kind {
			n++
		}
	}
	return n
}

func moveLabels(moves []Move) []string {
	out := make([]string, len(moves))
	for i, m := range moves {
		out[i] = m.Type + ":" + m.Label
	}
	return out
}

// BenchmarkEnumerateTokenBoard times one seat's enumeration on #6736's
// board: 150 and 204 permanents, most of them tokens with an activated
// or a mana ability. "nomemo" is the enumeration before #6736.
func BenchmarkEnumerateTokenBoard(b *testing.B) {
	for _, perKind := range []int{25, 34} {
		g, me := memoTokenBoard(b, perKind)
		for _, memo := range []bool{true, false} {
			name := fmt.Sprintf("permanents=%d/memo", len(g.Battlefield.Cards))
			if !memo {
				name = fmt.Sprintf("permanents=%d/nomemo", len(g.Battlefield.Cards))
			}
			b.Run(name, func(b *testing.B) {
				b.ReportAllocs()
				for range b.N {
					_, _ = enumerateWithMemo(b, g, me.ID, memo)
				}
			})
		}
	}
}
