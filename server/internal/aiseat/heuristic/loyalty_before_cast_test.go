package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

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
