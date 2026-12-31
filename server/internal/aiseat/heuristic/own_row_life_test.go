package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_row_life_test.go is Config.ChargeOwnRowLife (#10344): an own
// activated row's "you lose N life" comes off the activation's price, and
// one that is the bot's last life is never made.

const onyxPlusLabel = "Professor Onyx: +1: You lose 1 life. Look at the top three cards of your library. Put one of them into your hand and the rest into your graveyard."

// onyxPlusAt is judged158's seed 15830001 window (round 9, seq 1880) in
// small: the bot on `life` with Professor Onyx at loyalty 2, its +1
// declaring the two cards it mills and the 1 life it loses, and a land
// it can't cast anything with.
func onyxPlusAt(t *testing.T, life int) aiseat.Input {
	t.Helper()
	onyx := protocol.CardView{
		InstanceID: cardID(1), Name: "Professor Onyx",
		Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Legendary Planeswalker — Liliana", ManaCost: "{4}{B}{B}",
		KnownByYou: true, Counters: map[string]int{"loyalty": 2}, StartingLoyalty: 5,
		ActivatedAbilities: []protocol.ActivatedAbilityView{
			{Index: 0, Ref: "own:0", Label: onyxPlusLabel[len("Professor Onyx: "):], SorcerySpeed: true, LoyaltyCost: loyaltyp(1),
				Purpose: &protocol.PurposeView{SelfMills: 2, ControllerLosesLife: 1}},
		},
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(life), withLibraryCount(60)), newSeat(1, withLife(30))},
		withBattlefield(append([]protocol.CardView{onyx}, manaLands(3, 0, 100)...)...),
		withTurn(9, 0, "precombat_main"),
	)
	v.Turn.PriorityHolder = 0
	plus := legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: onyxPlusLabel, Source: uuid.MustParse(onyx.InstanceID),
		Params: mustJSON(t, map[string]any{"source_card_id": onyx.InstanceID, "ability_index": 0}),
		Cost:   &legal.MoveCost{Loyalty: 1},
	}
	return input(0, v, passMove(0), plus)
}

// On 1 life the +1 is the loss of the game: the bot passes. Develop
// activated it at +0.90 and lost on the spot.
func TestOnyxPlusIsNotTheBotsLastLife10344(t *testing.T) {
	in := onyxPlusAt(t, 1)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == onyxPlusLabel {
		t.Errorf("on 1 life the heuristic chose %q, which loses it the game", got)
	}
	c := heuristic.DefaultConfig()
	c.ChargeOwnRowLife = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(c), in)); got != onyxPlusLabel {
		t.Errorf("with ChargeOwnRowLife off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// At a comfortable life the 1 life is cheap and the +1 is still made.
func TestOnyxPlusAtACommanderTotal10344(t *testing.T) {
	in := onyxPlusAt(t, 30)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != onyxPlusLabel {
		t.Errorf("on 30 life the heuristic chose %q, want the +1", got)
	}
}

// The charge is the life's price on the curve: dearer near the danger
// zone than at a Commander total, and never a payoff.
func TestOwnRowLifeChargeGrowsAsLifeFalls10344(t *testing.T) {
	price := func(life int, on bool) float64 {
		in := onyxPlusAt(t, life)
		c := heuristic.DefaultConfig()
		c.ChargeOwnRowLife = on
		return valueOfMove(t, heuristic.NewWithConfig(c), in, 1)
	}
	high := price(30, false) - price(30, true)
	low := price(4, false) - price(4, true)
	if high < 0 || low <= high {
		t.Errorf("the charge is %.2f at 30 life and %.2f at 4; want it positive and dearer at 4", high, low)
	}
}
