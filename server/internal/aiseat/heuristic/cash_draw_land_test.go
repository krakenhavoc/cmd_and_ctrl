package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cash_draw_land_test.go pins #6765's Config.CashSpareDrawLands: Silent
// Clearing's "{1}, {T}, Sacrifice this land: Draw a card".

func silentClearing(id string) protocol.CardView {
	const label = "{1}, {T}, Sacrifice this land: Draw a card."
	draw := &protocol.PurposeView{Draws: 1, Answers: &[]string{"value"}}
	c := land(id, 0)
	c.Name, c.TypeLine = "Silent Clearing", "Land"
	c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, LifeCost: 1, Produced: "{W|B}"}}
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: label, Purpose: draw}}
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: label, ManaCost: "{1}", TapCost: true, SacrificeSelf: true, Purpose: draw}}
	c.Purpose = &protocol.PurposeView{LandEntry: "untapped"}
	return c
}

func basicPlains(id string) protocol.CardView {
	p := land(id, 0)
	p.Name, p.TypeLine = "Plains", "Basic Land — Plains"
	p.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{W}"}}
	return p
}

func noSpareDrawLands() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.CashSpareDrawLands = false
	return heuristic.NewWithConfig(cfg)
}

func plainsRow(n int) []protocol.CardView {
	var out []protocol.CardView
	for i := range n {
		out = append(out, basicPlains(cardID(100+i)))
	}
	return out
}

func TestSpareSilentClearingIsCashedIn(t *testing.T) {
	clearing := silentClearing(cardID(20))
	for _, c := range []struct {
		name   string
		others int
		step   string
		hand   []protocol.CardView
		want   bool
	}{
		{"seven other sources, last main phase", 7, "postcombat_main", nil, true},
		{"six, with the seventh land in hand", 6, "postcombat_main", []protocol.CardView{basicPlains(cardID(30))}, true},
		{"six, no land in hand", 6, "postcombat_main", nil, false},
		{"five, lands in hand", 5, "postcombat_main", []protocol.CardView{basicPlains(cardID(30)), basicPlains(cardID(31))}, false},
		{"first main phase: combat and the casts after it come first", 8, "precombat_main", nil, false},
		{"a nine-drop in hand still wants the land", 8, "postcombat_main", []protocol.CardView{spell(cardID(32), 0, "Nine", "{7}{W}{W}")}, false},
		{"an X spell in hand uses every mana", 8, "postcombat_main", []protocol.CardView{spell(cardID(33), 0, "X", "{X}{W}")}, false},
		{"its black is the only source of a colour in hand", 8, "postcombat_main", []protocol.CardView{spell(cardID(34), 0, "Black", "{1}{B}{B}")}, false},
	} {
		v := newView([]protocol.PlayerView{newSeat(0, withHand(c.hand...)), newSeat(1)}, withTurn(9, 0, c.step),
			withBattlefield(append(plainsRow(c.others), clearing)...))
		moves := []legal.Move{passMove(0), activateMove(t, 0, clearing.InstanceID, clearing.ActivatedAbilities[0].Label, &legal.MoveCost{Mana: "{1}"})}
		in := input(0, v, moves...)
		if got := decide(t, heuristic.New(), in).Index == 1; got != c.want {
			t.Errorf("%s: cashed in = %v, want %v", c.name, got, c.want)
		}
		if decide(t, noSpareDrawLands(), in).Index == 1 {
			t.Errorf("%s: cashed in with the switch off", c.name)
		}
	}
}

// A cast that wants the mana goes first: the draw is taken last.
func TestSpareSilentClearingWaitsForTheCast(t *testing.T) {
	clearing := silentClearing(cardID(20))
	bear := creature(cardID(40), 0, "Bear", 2, 2, withCost("{1}{W}"))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(bear)), newSeat(1)}, withTurn(9, 0, "postcombat_main"),
		withBattlefield(append(plainsRow(8), clearing)...))
	in := input(0, v, passMove(0), activateMove(t, 0, clearing.InstanceID, clearing.ActivatedAbilities[0].Label, &legal.MoveCost{Mana: "{1}"}),
		castMove(t, 0, bear.InstanceID, "Cast Bear"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Bear" {
		t.Errorf("chose %q, want the cast first", got)
	}
}

// Racers' Ring enters tapped, which leaves its draw its only other use; a
// land with a static ability that works on the battlefield is kept.
func TestOnlyALandWithNoOtherUseIsCashedIn(t *testing.T) {
	for label, want := range map[string]bool{"Enters tapped.": true, "Creatures you control have trample.": false} {
		ring := silentClearing(cardID(20))
		ring.AbilityRows = append(ring.AbilityRows, protocol.AbilityRowView{Kind: "static", Label: label})
		v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withTurn(9, 0, "postcombat_main"),
			withBattlefield(append(plainsRow(8), ring)...))
		in := input(0, v, passMove(0), activateMove(t, 0, ring.InstanceID, ring.ActivatedAbilities[0].Label, &legal.MoveCost{Mana: "{1}"}))
		if got := decide(t, heuristic.New(), in).Index == 1; got != want {
			t.Errorf("a land with %q: cashed in = %v, want %v", label, got, want)
		}
	}
}

// Of two land drops that buy nothing, the land that will be a card goes
// first once its mana is spare, and the Plains before that.
func TestSpareSilentClearingIsTheLandDrop(t *testing.T) {
	clearing, plains := silentClearing(cardID(20)), basicPlains(cardID(21))
	moves := []legal.Move{passMove(0), landMove(t, 0, plains.InstanceID), landMove(t, 0, clearing.InstanceID)}
	view := func(lands int) protocol.GameView {
		return newView([]protocol.PlayerView{newSeat(0, withHand(plains, clearing)), newSeat(1)},
			withTurn(9, 0, "precombat_main"), withBattlefield(plainsRow(lands)...))
	}
	chooses(t, heuristic.New(), moves, view(6), clearing.InstanceID)
	chooses(t, heuristic.New(), moves, view(5), plains.InstanceID)
	chooses(t, noSpareDrawLands(), moves, view(6), plains.InstanceID)
}
