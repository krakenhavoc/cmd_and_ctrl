package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sacrifice_engine_test.go covers Config.SacrificeKeepsEngines (#7401,
// #3615 judged37).

func sacEngineFlat() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.SacrificeKeepsEngines = false
	return c
}

// judged-38b22dfb-1723-s1 (seed 975507, T5, round 9): Promise of Loyalty
// asks the bot to keep one creature and sacrifice the rest. It has
// Emeria Angel, a flier that makes a Bird on every landfall, beside two
// of her 1/1 Bird tokens, and a land in hand. It kept a Bird.
func TestAKeepPickKeepsEmeriaAngel(t *testing.T) {
	angel := creature(cardID(1), 0, "Emeria Angel", 3, 3, keywords("flying"))
	angel.ManaCost = "{2}{W}{W}"
	angel.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Landfall — create a 1/1 Bird with flying",
		Purpose: &protocol.PurposeView{LandfallPayoff: &protocol.LandfallPayoffView{Tokens: 1}}}}
	bird := func(i int) protocol.CardView {
		b := creature(cardID(2+i), 0, "Bird", 1, 1, keywords("flying"))
		b.TypeLine = "Token Creature — Bird"
		b.IsToken = true
		return b
	}
	b1, b2 := bird(0), bird(1)
	const choiceID = "c-7401-keep"
	ch := protocol.PendingChoiceView{ID: choiceID, Kind: "own_permanents", Chooser: seatID(0).String(),
		Reason:  "Promise of Loyalty — choose a creature you control to keep; you sacrifice the rest",
		Options: []protocol.CardView{angel, b1, b2}, ChooseMin: 1, ChooseMax: 1, Count: 1}
	bf := append(lands(5), angel, b1, b2)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(land(cardID(90), 0))), newSeat(1)},
		withTurn(5, 1, "precombat_main"), withBattlefield(bf...), withChoice(ch))
	in := input(0, v,
		choiceMove(t, 0, choiceID, "keep the Bird", map[string]any{"card_ids": []string{b1.InstanceID}}),
		choiceMove(t, 0, choiceID, "keep Emeria Angel", map[string]any{"card_ids": []string{angel.InstanceID}}),
		choiceMove(t, 0, choiceID, "keep the other Bird", map[string]any{"card_ids": []string{b2.InstanceID}}),
	)
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(sacEngineFlat()), in)); got == "keep Emeria Angel" {
		t.Fatalf("with SacrificeKeepsEngines off it kept the Angel; the test shows nothing")
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "keep Emeria Angel" {
		t.Errorf("chose %q, want Emeria Angel", got)
	}
}

// judged-cda17709-1743-s2 (seed 975605, T6, round 10): The Eldest
// Reborn's chapter I has the bot sacrifice a creature or planeswalker.
// Stridehangar Automaton, 1/4, gives its Thopter token +1/+1; the bot
// gave up the Automaton (−3.3) over the 2/2 Thopter (−4.4).
func TestASacrificeKeepsTheAnthemOverItsThopter(t *testing.T) {
	auto := creature(cardID(1), 0, "Stridehangar Automaton", 1, 4)
	auto.TypeLine = "Artifact Creature — Construct"
	auto.ManaCost = "{3}"
	auto.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "Thopters you control get +1/+1."}}
	th := creature(cardID(2), 0, "Thopter", 2, 2, keywords("flying"))
	th.TypeLine = "Token Artifact Creature — Thopter"
	th.IsToken = true
	auto.Anthems = []protocol.AnthemView{{Power: 1, Toughness: 1, Creatures: []string{th.InstanceID}}}
	const choiceID = "c-7401-sac"
	ch := protocol.PendingChoiceView{ID: choiceID, Kind: "sacrifice_choice", Chooser: seatID(0).String(),
		Reason: "The Eldest Reborn — sacrifice a creature or planeswalker"}
	bf := append(lands(5), auto, th)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withTurn(6, 1, "precombat_main"), withBattlefield(bf...), withChoice(ch))
	in := input(0, v,
		choiceMove(t, 0, choiceID, "sacrifice the Automaton", map[string]any{"card_ids": []string{auto.InstanceID}}),
		choiceMove(t, 0, choiceID, "sacrifice the Thopter", map[string]any{"card_ids": []string{th.InstanceID}}),
	)
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(sacEngineFlat()), in)); got != "sacrifice the Automaton" {
		t.Fatalf("with SacrificeKeepsEngines off it chose %q, want the old pick; the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "sacrifice the Thopter" {
		t.Errorf("chose %q, want the Thopter token", got)
	}
}
