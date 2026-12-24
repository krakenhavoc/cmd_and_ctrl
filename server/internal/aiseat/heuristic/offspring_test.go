package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// offspring_test.go is #7653's Config.PriceOffspring
// (judged-5290e795-1043-s3, Thopter Engineer) and Config.ExtraBodiesBlock
// (judged-36bbacb5-1410-s0, Prosperous Bandit at 3 life).

func offspringCard(key string, opts ...cardOpt) protocol.CardView {
	opts = append([]cardOpt{func(c *protocol.CardView) {
		c.ManaCost = "{2}{R}"
		c.OptionalCosts = []protocol.OptionalCostView{{Index: 0, Key: key, Label: "Offspring {2}", ManaCost: "{2}"}}
	}}, opts...)
	return creature(cardID(1), 0, "Parent", 2, 2, opts...)
}

// offspringMoves is the plain cast and the one that pays for the copy.
func offspringMoves(t *testing.T) (plain, paid legal.Move) {
	plain = castMove(t, 0, cardID(1), "Cast Parent")
	plain.Cost = &legal.MoveCost{Mana: "{2}{R}"}
	paid = castMove(t, 0, cardID(1), "Cast Parent (Offspring {2})")
	paid.Params = mustJSON(t, map[string]any{"instance_id": cardID(1), "from_zone": "hand", "optional_costs": []int{0}})
	paid.Cost = &legal.MoveCost{Mana: "{2}{R}{2}"}
	return plain, paid
}

func TestOffspringCopyIsPriced(t *testing.T) {
	off := heuristic.DefaultConfig()
	off.PriceOffspring = false
	copyWorth := func(pol *heuristic.Policy, c protocol.CardView) float64 {
		plain, paid := offspringMoves(t)
		v := newView([]protocol.PlayerView{newSeat(0, withHand(c)), newSeat(1)},
			withBattlefield(forests(6, 20)...), withTurn(9, 0, "precombat_main"))
		return valueOf(t, pol, v, 2, passMove(0), plain, paid) - valueOf(t, pol, v, 1, passMove(0), plain, paid)
	}
	legendary := func(c *protocol.CardView) { c.TypeLine = "Legendary Creature — Human" }
	thopter := func(c *protocol.CardView) {
		c.Purpose = &protocol.PurposeView{Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 1, CreatureTokenToughness: 1,
			CreatureTokenKeywords: "flying"}
	}
	bare := copyWorth(heuristic.New(), offspringCard("offspring"))
	if bare < 0.5 {
		t.Errorf("a 1/1 copy adds %.2f, want a token's worth", bare)
	}
	if got := copyWorth(heuristic.New(), offspringCard("granted-offspring", thopter)); got <= bare+0.5 {
		t.Errorf("a copy that makes a Thopter of its own adds %.2f, want more than the bare %.2f", got, bare)
	}
	if got := copyWorth(heuristic.New(), offspringCard("granted-offspring", legendary)); got != 0 {
		t.Errorf("a legendary copy adds %.2f, want 0: the legend rule takes it", got)
	}
	if got := copyWorth(heuristic.New(), offspringCard("granted-offspring-not-legendary", legendary)); got < 0.5 {
		t.Errorf("a copy that isn't legendary adds %.2f, want a token's worth", got)
	}
	if got := copyWorth(heuristic.New(), offspringCard("kicker")); got != 0 {
		t.Errorf("an undeclared kicker adds %.2f, want 0", got)
	}
	if got := copyWorth(heuristic.NewWithConfig(off), offspringCard("offspring")); got != 0 {
		t.Errorf("with PriceOffspring off the copy adds %.2f; the test no longer shows the difference", got)
	}
}

// The mana for the copy still goes to a second spell worth more.
func TestOffspringLeavesManaForASecondSpell(t *testing.T) {
	plain, paid := offspringMoves(t)
	second := creature(cardID(2), 0, "Bear", 3, 3, func(c *protocol.CardView) { c.ManaCost = "{1}{R}" })
	bear := castMove(t, 0, cardID(2), "Cast Bear")
	bear.Cost = &legal.MoveCost{Mana: "{1}{R}"}
	var lands []protocol.CardView
	for i := 0; i < 5; i++ {
		lands = append(lands, manaLand(cardID(20+i), 0, "Mountain", "Basic Land — Mountain", "{R}"))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(offspringCard("offspring"), second)), newSeat(1)},
		withBattlefield(lands...), withTurn(9, 0, "precombat_main"))
	d, tr, err := heuristic.New().DecideTraced(context.Background(), input(0, v, passMove(0), plain, paid, bear))
	if err != nil {
		t.Fatal(err)
	}
	if d.Index == 2 || len(tr.Plan) != 2 {
		t.Errorf("chose move %d with plan %+v, want the plain cast and the Bear planned together", d.Index, tr.Plan)
	}
}

func TestExtraBodiesBlockAtLowLife(t *testing.T) {
	plain, paid := offspringMoves(t)
	off := heuristic.DefaultConfig()
	off.ExtraBodiesBlock = false
	price := func(pol *heuristic.Policy, life int, attackers int) float64 {
		board := forests(6, 20)
		for i := 0; i < attackers; i++ {
			board = append(board, creature(cardID(40+i), 1, "Wolf", 2, 2))
		}
		v := newView([]protocol.PlayerView{newSeat(0, withLife(life), withHand(offspringCard("offspring"))), newSeat(1)},
			withBattlefield(board...), withTurn(9, 0, "precombat_main"))
		return valueOf(t, pol, v, 2, passMove(0), plain, paid)
	}
	was := price(heuristic.NewWithConfig(off), 3, 3)
	if got := price(heuristic.New(), 3, 3); got < was+1 || got > was+3.01 {
		t.Errorf("at 3 life before three Wolves the copy's block adds %.2f, want between 1 and the cap of 3", got-was)
	}
	if got := price(heuristic.New(), 3, 1); got != price(heuristic.NewWithConfig(off), 3, 1) {
		t.Errorf("against one Wolf the first body blocks, and the second still scored %.2f", got)
	}
	if got := price(heuristic.New(), 40, 3); got != price(heuristic.NewWithConfig(off), 40, 3) {
		t.Errorf("at 40 life the copy's block changed the price to %.2f", got)
	}
}
