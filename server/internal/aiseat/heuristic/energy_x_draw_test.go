package heuristic_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// energy_x_draw_test.go covers Config.EnergyXDrawsToRoom (#8946): the bot
// names the X that fills its hand for Sphinx of the Revelation's "Pay X
// {E}: Draw X cards.", and takes it over the largest X.

func TestEnergyXDrawsToRoomSwitch(t *testing.T) {
	if !heuristic.DefaultConfig().EnergyXDrawsToRoom || heuristic.BaselineConfig().EnergyXDrawsToRoom {
		t.Error("want EnergyXDrawsToRoom on in DefaultConfig and off in BaselineConfig")
	}
}

const sphinxXLabel = "Sphinx of the Revelation: {W}{U}{U}, {T}, Pay X {E}: Draw X cards."

// sphinxXInput is data130's seed 13010201 window (game 50547f8b, round 9,
// seq 1748): the creative-energy seat's own precombat main, an empty hand,
// eight lands and 19 energy, Sphinx of the Revelation untapped. It is
// offered the draw at X=19, as the enumerator announces it, and at every X
// the policy names.
func sphinxXInput(t *testing.T, cfg heuristic.Config, opts ...seatOpt) (aiseat.Input, []int) {
	t.Helper()
	id := cardID(30)
	sphinx := creature(id, 0, "Sphinx of the Revelation", 4, 5, keywords("flying", "lifelink"))
	sphinx.TypeLine, sphinx.ManaCost = "Artifact Creature — Sphinx", "{3}{W}{U}"
	sphinx.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: "{W}{U}{U}, {T}, Pay X {E}: Draw X cards.", TapCost: true,
		ManaCost: "{W}{U}{U}", EnergyCostX: true, DemandsX: true,
		Purpose: &protocol.PurposeView{Answers: &[]string{"value"}, DrawsIsX: true},
	}}
	sphinx.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: sphinx.ActivatedAbilities[0].Label, Purpose: sphinx.ActivatedAbilities[0].Purpose}}
	v := newView([]protocol.PlayerView{newSeat(0, append([]seatOpt{func(p *protocol.PlayerView) { p.Energy = 19 }}, opts...)...), newSeat(1)},
		withBattlefield(append([]protocol.CardView{sphinx}, manaLandsAnyColour(8)...)...), withTurn(9, 0, "precombat_main"))

	lo, hi := 1, 19
	xs := []int{hi}
	if offer := heuristic.NewWithConfig(cfg).XOffer(input(0, v)); offer != nil {
		for _, x := range offer(uuid.MustParse(id), lo, hi) {
			if x != hi {
				xs = append(xs, x)
			}
		}
	}
	moves := []legal.Move{passMove(0)}
	for _, x := range xs {
		m := activateMove(t, 0, id, fmt.Sprintf("%s for X=%d", sphinxXLabel, x), &legal.MoveCost{Energy: x})
		m.Params = mustJSON(t, map[string]any{"source_card_id": id, "ability_index": 0, "x_value": x})
		m.Value = &legal.MoveValue{Kind: legal.ValueX, Min: &lo, Max: &hi}
		moves = append(moves, m)
	}
	return input(0, v, moves...), xs
}

// The room is the seven-card hand plus the one card played before this
// turn's cleanup: X=8. The bot draws eight and keeps eleven energy.
func TestSphinxDrawsTheHandsRoom(t *testing.T) {
	in, xs := sphinxXInput(t, heuristic.DefaultConfig())
	if len(xs) != 2 || xs[1] != 8 {
		t.Fatalf("offered X %v, want 19 and 8", xs)
	}
	d, err := heuristic.New().Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := in.Moves[d.Index].Label, sphinxXLabel+" for X=8"; got != want {
		t.Errorf("took %q (%s), want %q", got, d.Reason, want)
	}
}

// Off, the policy names no X and the one largest announcement is all
// there is, as before.
func TestSphinxDrawsTheLargestXWithTheSwitchOff(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	cfg.EnergyXDrawsToRoom = false
	if _, xs := sphinxXInput(t, cfg); len(xs) != 1 {
		t.Errorf("offered X %v with the switch off, want only 19", xs)
	}
}

// With a hand already past its room, the offer is the smallest X, never
// one outside the range.
func TestSphinxOfferStaysInTheRange(t *testing.T) {
	if _, xs := sphinxXInput(t, heuristic.DefaultConfig(), withHandCount(9)); len(xs) != 2 || xs[1] != 1 {
		t.Errorf("offered X %v at nine cards in hand, want 19 and 1", xs)
	}
}
