package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// loyalty_before_cast_test.go is Config.LoyaltyBeforeCast: a free plus
// loyalty ability goes before a cast in the bot's own main phase.

// The suite's free-before-hold-09be7838-1024-s1 in small: Elspeth on 4
// and an exile at an opposing indestructible God. The +1 goes first; the
// cast is offered again in the next window.
func TestFreePlusAbilityBeforeTheCast(t *testing.T) {
	e := protocol.CardView{
		InstanceID: cardID(1), Name: "Elspeth, Sun's Champion",
		Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Legendary Planeswalker — Elspeth", ManaCost: "{4}{W}{W}",
		KnownByYou: true, Counters: map[string]int{"loyalty": 4}, StartingLoyalty: 4,
		ActivatedAbilities: []protocol.ActivatedAbilityView{
			{Index: 0, Ref: "own:0", Label: "+1: Create three 1/1 white Soldier creature tokens.", SorcerySpeed: true, LoyaltyCost: loyaltyp(1)},
		},
	}
	god := creature(cardID(2), 1, "Purphoros", 6, 5, func(c *protocol.CardView) {
		c.Abilities = []string{"indestructible"}
	})
	unmaking := cardID(20)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(myUnmaking(unmaking))), newSeat(1)},
		withBattlefield(append([]protocol.CardView{e, god}, manaLands(3, 0, 100)...)...),
		withTurn(9, 0, "precombat_main"),
	)
	v.Turn.PriorityHolder = 0
	plus := legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: elspethPlus, Source: uuid.MustParse(e.InstanceID),
		Params: mustJSON(t, map[string]any{"source_card_id": e.InstanceID, "ability_index": 0}),
		Cost:   &legal.MoveCost{Loyalty: 1},
	}
	in := input(0, v, passMove(0), plus, castMove(t, 0, unmaking, "Unmake the God", cardTarget(god.InstanceID)))
	c := heuristic.DefaultConfig()
	c.HoldInstantRemoval = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(c), in)); got != elspethPlus {
		t.Errorf("the heuristic chose %q, want the free +1 first", got)
	}
	c.LoyaltyBeforeCast = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(c), in)); got != "Unmake the God" {
		t.Errorf("with LoyaltyBeforeCast off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// #8186: the plus is the walker's one activation this turn, so it does
// not go before the cast when the same walker's minus is priced above
// it. Seed 11300300 round 7 in small: Professor Onyx's +1 before an
// exile, with its −3 edict at an opponent's lone 6/5 on offer.
func TestBeforeCastYieldsToOwnLoyalty8186(t *testing.T) {
	const (
		onyxPlus  = "Professor Onyx: +1: You lose 1 life. Look at the top three cards of your library."
		onyxMinus = "Professor Onyx: −3: Each opponent sacrifices a creature."
	)
	onyx := protocol.CardView{
		InstanceID: cardID(1), Name: "Professor Onyx",
		Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Legendary Planeswalker — Liliana", ManaCost: "{4}{B}{B}",
		KnownByYou: true, Counters: map[string]int{"loyalty": 5}, StartingLoyalty: 5,
		ActivatedAbilities: []protocol.ActivatedAbilityView{
			{Index: 0, Ref: "own:0", Label: "+1: You lose 1 life. Look at the top three cards of your library.", SorcerySpeed: true, LoyaltyCost: loyaltyp(1)},
			{Index: 1, Ref: "own:1", Label: "−3: Each opponent sacrifices a creature.", SorcerySpeed: true, LoyaltyCost: loyaltyp(-3)},
		},
	}
	god := creature(cardID(2), 1, "Purphoros", 6, 5, func(c *protocol.CardView) {
		c.Abilities = []string{"indestructible"}
	})
	unmaking := cardID(20)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(myUnmaking(unmaking))), newSeat(1)},
		withBattlefield(append([]protocol.CardView{onyx, god}, manaLands(3, 0, 100)...)...),
		withTurn(9, 0, "precombat_main"),
	)
	v.Turn.PriorityHolder = 0
	activate := func(label string, index, loyalty int) legal.Move {
		return legal.Move{
			Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
			Label: label, Source: uuid.MustParse(onyx.InstanceID),
			Params: mustJSON(t, map[string]any{"source_card_id": onyx.InstanceID, "ability_index": index}),
			Cost:   &legal.MoveCost{Loyalty: loyalty},
		}
	}
	in := input(0, v, passMove(0), activate(onyxPlus, 0, 1), activate(onyxMinus, 1, -3),
		castMove(t, 0, unmaking, "Unmake the God", cardTarget(god.InstanceID)))
	c := heuristic.DefaultConfig()
	c.HoldInstantRemoval = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(c), in)); got == onyxPlus {
		t.Errorf("the heuristic chose %q before the cast over its own dearer −3", got)
	}
	c.BeforeCastYieldsToOwnLoyalty = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(c), in)); got != onyxPlus {
		t.Errorf("with BeforeCastYieldsToOwnLoyalty off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// #9994 part 2: seed 12910106, round 9, in small. Ugin, Eye of the
// Storms's +2 (3 life and a card) waited behind Liliana, Dreadhorde
// General, and an opponent's Beast Within on Ugin lost it. With an
// opponent holding open mana the self-contained +2 goes first; tapped
// out, or with a +1 that makes tokens, the ranking keeps the cast.
func TestSelfContainedPlusBeforeAPermanentCast9994(t *testing.T) {
	const (
		uginPlus   = "Ugin, Eye of the Storms: +2: You gain 3 life and draw a card."
		tokenPlus  = "Ugin, Eye of the Storms: +2: Create a 2/2 Spirit creature token."
		castLabel  = "Cast Liliana, Dreadhorde General"
		lilianaTxt = "Whenever a creature you control dies, draw a card."
	)
	build := func(oppOpen bool, plus protocol.PurposeView, label string) (aiseat.Input, legal.Move) {
		ugin := protocol.CardView{
			InstanceID: cardID(1), Name: "Ugin, Eye of the Storms",
			Owner: seatID(0).String(), Controller: seatID(0).String(),
			TypeLine: "Legendary Planeswalker — Ugin", ManaCost: "{7}",
			KnownByYou: true, Counters: map[string]int{"loyalty": 7}, StartingLoyalty: 7,
			ActivatedAbilities: []protocol.ActivatedAbilityView{
				{Index: 0, Ref: "own:0", Label: label[len("Ugin, Eye of the Storms: "):], SorcerySpeed: true, LoyaltyCost: loyaltyp(2), Purpose: &plus},
			},
		}
		lili := spell(cardID(20), 0, "Liliana, Dreadhorde General", "{4}{B}{B}")
		lili.TypeLine = "Legendary Planeswalker — Liliana"
		lili.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: lilianaTxt}}
		opp := manaLands(3, 1, 200)
		if !oppOpen {
			for i := range opp {
				opp[i].Tapped = true
			}
		}
		board := append([]protocol.CardView{ugin}, manaLands(6, 0, 100)...)
		v := newView(
			[]protocol.PlayerView{newSeat(0, withHand(lili)), newSeat(1, withHandCount(3))},
			withBattlefield(append(board, opp...)...),
			withTurn(9, 0, "precombat_main"),
		)
		v.Turn.PriorityHolder = 0
		plusMove := legal.Move{
			Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
			Label: label, Source: uuid.MustParse(ugin.InstanceID),
			Params: mustJSON(t, map[string]any{"source_card_id": ugin.InstanceID, "ability_index": 0}),
			Cost:   &legal.MoveCost{Loyalty: 2},
		}
		return input(0, v, passMove(0), plusMove, castMove(t, 0, lili.InstanceID, castLabel)), plusMove
	}
	draw := protocol.PurposeView{Draws: 1, LifeGain: 3}

	in, _ := build(true, draw, uginPlus)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != uginPlus {
		t.Errorf("with an opponent's mana open the heuristic chose %q, want Ugin's +2 first", got)
	}
	c := heuristic.DefaultConfig()
	c.LoyaltyBeforeCast = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(c), in)); got != castLabel {
		t.Errorf("with LoyaltyBeforeCast off the heuristic chose %q; the test no longer shows the difference", got)
	}
	c = heuristic.DefaultConfig()
	c.LoyaltyBeforePermanentCast = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(c), in)); got != castLabel {
		t.Errorf("with LoyaltyBeforePermanentCast off the heuristic chose %q, want the cast first as before #9994", got)
	}
	in, _ = build(false, draw, uginPlus)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != castLabel {
		t.Errorf("with the opponent tapped out the heuristic chose %q, want the ranking's cast", got)
	}
	in, _ = build(true, protocol.PurposeView{Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 2, CreatureTokenToughness: 2}, tokenPlus)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != castLabel {
		t.Errorf("with a token-making +2 the heuristic chose %q, want the ranking's cast", got)
	}
}
