package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// convert_pick_test.go covers Config.PriceConvertPicks (#6764): Currency
// Converter's "put a card exiled with this artifact into its owner's
// graveyard", asked after its tap is paid, chose nothing 12 of 12 times in
// round 12 and in judged22's judged-edc8a9d9-2098-s0.

func converterPick(t *testing.T, cfg heuristic.Config, exiled ...protocol.CardView) string {
	t.Helper()
	converter := artifact(cardID(1), 0, "Currency Converter")
	converter.Tapped = true
	seat := newSeat(0)
	v := newView([]protocol.PlayerView{seat, newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append(lands(8), converter)...),
		withTurn(10, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "convert", Kind: "choose_cards", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
			Source: converter.InstanceID, Reason: "Currency Converter — put a card exiled with this artifact into its owner's graveyard",
			Options: exiled, ChooseMax: 1, ChooseDestination: "graveyard_for_token",
		}))
	in := input(0, v, choiceMove(t, 0, "convert", "choose nothing", map[string]any{}))
	for _, c := range exiled {
		in.Moves = append(in.Moves, choiceMove(t, 0, "convert", "choose "+c.Name, map[string]any{"card_ids": []string{c.InstanceID}}))
	}
	return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

func convertFlat() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.PriceConvertPicks = false
	return c
}

func TestConvertPicksSwitch(t *testing.T) {
	if heuristic.BaselineConfig().PriceConvertPicks || !heuristic.DefaultConfig().PriceConvertPicks {
		t.Error("want PriceConvertPicks on in DefaultConfig and off in BaselineConfig")
	}
}

// judged-edc8a9d9-2098-s0's shape: Millikin, an Island and a dual exiled.
// The nonland card's 2/2 Rogue beats a Treasure the hand does not need,
// and any pick beats nothing. With the switch off the empty answer,
// offered first, is kept.
func TestCurrencyConverterMakesTheRogue(t *testing.T) {
	millikin := creature(cardID(20), 0, "Millikin", 0, 1)
	millikin.TypeLine, millikin.ManaCost = "Artifact Creature — Construct", "{2}"
	island := land(cardID(21), 0)
	island.Name, island.TypeLine = "Island", "Basic Land — Island"
	if got := converterPick(t, heuristic.DefaultConfig(), millikin, island); got != "choose Millikin" {
		t.Errorf("chose %q, want Millikin for the 2/2 Rogue", got)
	}
	if got := converterPick(t, convertFlat(), millikin, island); got != "choose nothing" {
		t.Errorf("with PriceConvertPicks off it chose %q; the test no longer shows the difference", got)
	}
}

// With only a land exiled, its Treasure is still taken over nothing.
func TestCurrencyConverterTakesTheTreasure(t *testing.T) {
	island := land(cardID(21), 0)
	island.Name, island.TypeLine = "Island", "Basic Land — Island"
	if got := converterPick(t, heuristic.DefaultConfig(), island); got != "choose Island" {
		t.Errorf("chose %q, want the Island for a Treasure", got)
	}
}
