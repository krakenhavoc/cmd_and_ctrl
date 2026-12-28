package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// lootTwo is a "discard two cards" prompt over hand at `lands` Command
// Towers, its own main phase with the land drop unused: one answer per pair.
func lootTwo(t *testing.T, lands int, hand ...protocol.CardView) aiseat.Input {
	t.Helper()
	return discardPrompt(t, "discard_from_hand", "Faithless Looting — discard 2 cards", 2, lands, hand...)
}

// discardPrompt is a prompt of kind over hand naming min to 2 cards, one
// answer per subset.
func discardPrompt(t *testing.T, kind, reason string, min, lands int, hand ...protocol.CardView) aiseat.Input {
	t.Helper()
	const choiceID = "choice-loot"
	bf := manaLands(lands, 0, 100)
	for i := range bf {
		bf[i].Name = "Command Tower"
		bf[i].TypeLine = "Land"
		bf[i].ManaAbilities[0].Produced = "{W|U|B|R|G}"
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1), newSeat(2)},
		withBattlefield(bf...), withTurn(5, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: choiceID, Kind: kind, Chooser: seatID(0).String(),
			FromPlayer: seatID(0).String(), Reason: reason, Options: hand,
			ChooseMin: min, ChooseMax: 2, Count: 2,
		}))
	in := input(0, v)
	if min == 0 {
		in.Moves = append(in.Moves, choiceMove(t, 0, choiceID, "discard nothing", map[string]any{"card_ids": []string{}}))
	}
	for i := range hand {
		if min <= 1 {
			in.Moves = append(in.Moves, choiceMove(t, 0, choiceID, "discard "+hand[i].Name,
				map[string]any{"card_ids": []string{hand[i].InstanceID}}))
		}
		for j := i + 1; j < len(hand); j++ {
			in.Moves = append(in.Moves, choiceMove(t, 0, choiceID, "discard "+hand[i].Name+" + "+hand[j].Name,
				map[string]any{"card_ids": []string{hand[i].InstanceID, hand[j].InstanceID}}))
		}
	}
	return in
}

// Config.PromptPricesKeptHand (prompt_kept_hand.go, #9689), from bot275
// seed 27510014 turn 5: six sources, the land drop unused, and two lands
// in hand. Each land beside the other reached RampWantCap, so the loot
// threw both away; priced against the hand it keeps, one land stays.
func TestLootKeepsALandItsOtherLandCovered(t *testing.T) {
	blast := sorcery(cardID(1), 0, "Vandalblast", "{R}", nil)
	mountain := land(cardID(2), 0)
	wilds := land(cardID(3), 0, func(c *protocol.CardView) { c.Name = "Evolving Wilds" })
	dragon := creature(cardID(4), 0, "Rapacious Dragon", 3, 3, withCost("{4}{R}"))
	warp := spell(cardID(5), 0, "Chaos Warp", "{2}{R}")
	warp.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	in := lootTwo(t, 6, blast, mountain, wilds, dragon, warp)

	off := heuristic.DefaultConfig()
	off.PromptPricesKeptHand = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "discard Mountain + Evolving Wilds" {
		t.Fatalf("PromptPricesKeptHand off chose %q, want both lands (the old answer): the test shows nothing", got)
	}
	got := chose(t, in, decide(t, heuristic.New(), in))
	if !strings.Contains(got, "Vandalblast") {
		t.Errorf("chose %q, want Vandalblast and one land: the other land is the turn's drop", got)
	}
}

// With seven sources a land is past the cap either way: the loot still
// throws both away.
func TestLootPitchesBothLandsPastTheCap(t *testing.T) {
	blast := sorcery(cardID(1), 0, "Vandalblast", "{R}", nil)
	mountain := land(cardID(2), 0)
	wilds := land(cardID(3), 0, func(c *protocol.CardView) { c.Name = "Evolving Wilds" })
	dragon := creature(cardID(4), 0, "Rapacious Dragon", 3, 3, withCost("{4}{R}"))
	warp := spell(cardID(5), 0, "Chaos Warp", "{2}{R}")
	warp.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	in := lootTwo(t, 7, blast, mountain, wilds, dragon, warp)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "discard Mountain + Evolving Wilds" {
		t.Errorf("chose %q at seven sources, want both lands", got)
	}
}

// The same hand under Fable of the Mirror-Breaker's chapter II, a
// choose_cards prompt that keeps its kept cards' price (valueKeptInHand):
// with the switch on, its answer keeps a land.
func TestRummageKeepsALandItsOtherLandCovered(t *testing.T) {
	blast := sorcery(cardID(1), 0, "Vandalblast", "{R}", nil)
	mountain := land(cardID(2), 0)
	wilds := land(cardID(3), 0, func(c *protocol.CardView) { c.Name = "Evolving Wilds" })
	dragon := creature(cardID(4), 0, "Rapacious Dragon", 3, 3, withCost("{4}{R}"))
	warp := spell(cardID(5), 0, "Chaos Warp", "{2}{R}")
	warp.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	in := discardPrompt(t, "choose_cards", "Fable of the Mirror-Breaker — discard up to two cards, then draw that many", 0, 6,
		blast, mountain, wilds, dragon, warp)
	off := heuristic.DefaultConfig()
	off.PromptPricesKeptHand = false
	was := chose(t, in, decide(t, heuristic.NewWithConfig(off), in))
	got := chose(t, in, decide(t, heuristic.New(), in))
	if was != "discard Mountain + Evolving Wilds" {
		t.Fatalf("PromptPricesKeptHand off chose %q, want both lands (seed 27510014's answer): the test shows nothing", was)
	}
	if got == "discard Mountain + Evolving Wilds" {
		t.Errorf("chose %q, want an answer that keeps a land", got)
	}
}
