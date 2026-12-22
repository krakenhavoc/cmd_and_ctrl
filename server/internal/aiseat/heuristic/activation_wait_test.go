package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// activation_wait_test.go is #7217's Config.ActivationsWaitOffTurn
// (activation_wait.go). The three judged windows are strength positions
// (suite/issue7217_test.go); these pin the edges.

const bellLabel = "Temple Bell: {T}: Each player draws a card"

// bellTable is seat 0's precombat main with Temple Bell and `untapped`
// of five lands untapped, the land drop used.
func bellTable(t *testing.T, untapped int) aiseat.Input {
	t.Helper()
	bell := protocol.CardView{
		InstanceID: cardID(1), Name: "Temple Bell", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Artifact", ManaCost: "{3}", KnownByYou: true,
		ActivatedAbilities: []protocol.ActivatedAbilityView{{
			Index: 0, Ref: "own:0", Label: "{T}: Each player draws a card", TapCost: true,
			Purpose: &protocol.PurposeView{Answers: &[]string{"value"}},
		}},
	}
	lands := manaLands(5, 0, 100)
	for i := untapped; i < len(lands); i++ {
		lands[i].Tapped = true
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHandCount(3), landPlayed(1)), newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4))},
		withBattlefield(append([]protocol.CardView{bell}, lands...)...), withTurn(9, 0, "precombat_main"),
	)
	m := legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: bellLabel, Source: uuid.MustParse(bell.InstanceID),
		Params: mustJSON(t, map[string]any{"source_card_id": bell.InstanceID, "ability_index": 0}),
	}
	return input(0, v, passMove(0), m)
}

// With every land tapped and the land drop used, the card drawn now has
// no use this turn: the Bell waits (the end step before the bot's turn
// takes it, ADR 0126 §5). With mana up, the card may be cast now.
func TestTempleBellWaitsOnlyWithNothingToUseTheCard(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	cfg.ActivationsWaitOffTurn = false
	off := heuristic.NewWithConfig(cfg)
	tapped := bellTable(t, 0)
	if got := chose(t, tapped, decide(t, off, tapped)); got != bellLabel {
		t.Fatalf("switch off, tapped out: chose %q; want the Bell, or the test shows nothing", got)
	}
	if d := decide(t, heuristic.New(), tapped); chose(t, tapped, d) != "Pass priority" {
		t.Errorf("tapped out: chose %q (%s); want the Bell held", chose(t, tapped, d), d.Reason)
	}
	open := bellTable(t, 3)
	if d := decide(t, heuristic.New(), open); chose(t, open, d) != bellLabel {
		t.Errorf("three lands up: chose %q (%s); want the Bell now", chose(t, open, d), d.Reason)
	}
}

// A fetch held in the bot's main phase is cracked in the end step before
// the bot's turn, at PassThreshold; in another opponent's end step it
// keeps InstantThreshold.
func TestWaitingFetchIsCrackedBeforeMyTurn(t *testing.T) {
	at := func(active int) aiseat.Input {
		misty := fetchLand(cardID(1), 1)
		misty.ActivatedAbilities[0].Purpose.LandsUntapped = 1
		misty.ActivatedAbilities[0].LifeCost = 1
		v := newView(
			[]protocol.PlayerView{newSeat(0, withHandCount(2)), newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4))},
			withBattlefield(append([]protocol.CardView{misty}, manaLands(3, 0, 100)...)...), withTurn(9, active, "end"),
		)
		v.Turn.PriorityHolder = 0
		fetch := fetchMove(t, misty.InstanceID)
		fetch.Cost = &legal.MoveCost{Life: 1}
		return input(0, v, passMove(0), fetch)
	}
	cfg := heuristic.DefaultConfig()
	cfg.ActivationsWaitOffTurn = false
	last := at(3)
	if got := chose(t, last, decide(t, heuristic.NewWithConfig(cfg), last)); got != "Pass priority" {
		t.Fatalf("switch off: chose %q; want the pass, or the test shows nothing", got)
	}
	if d := decide(t, heuristic.New(), last); last.Moves[d.Index].Kind != legal.KindActivate {
		t.Errorf("end step before my turn: chose %q (%s); want the fetch cracked", chose(t, last, d), d.Reason)
	}
	early := at(1)
	if got := chose(t, early, decide(t, heuristic.New(), early)); got != "Pass priority" {
		t.Errorf("seat 1's end step: chose %q; want the pass", got)
	}
}
