package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

func xAtZero() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.XCardsByMana = false
	return heuristic.NewWithConfig(cfg)
}

// #9420: explore keeps Walking Ballista on top with mana for it.
func TestExploreKeepsAnXCreature(t *testing.T) {
	v := exploreView(protocol.RevealedCardView{Name: "Walking Ballista", ManaCost: "{X}{X}", TypeLine: "Artifact Creature — Construct"})
	in := input(0, v,
		choiceMove(t, 0, "explore", "bin it", map[string]any{"apply": true}),
		choiceMove(t, 0, "explore", "keep it", map[string]any{"apply": false}))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "keep it" {
		t.Errorf("chose %q, want the Ballista kept", got)
	}
	if got := chose(t, in, decide(t, xAtZero(), in)); got != "bin it" {
		t.Errorf("with the switch off chose %q; the test shows no difference", got)
	}
}

// #9420: a discard gives up the 2/2 before the X creature it has the mana to
// cast as a 5/5.
func TestDiscardKeepsAnXCreature(t *testing.T) {
	hydra := creature(cardID(1), 0, "Hydra", 0, 0)
	hydra.ManaCost = "{X}{R}{R}"
	hydra.Purpose = &protocol.PurposeView{EntryCounters: &[]protocol.EntryCounterView{{Kind: "+1/+1", AmountIsX: true}}}
	bear := creature(cardID(2), 0, "Bear", 2, 2)
	hand := []protocol.CardView{hydra, bear}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)},
		withTurn(5, 1, "precombat_main"),
		withChoice(protocol.PendingChoiceView{ID: "rot", Kind: "discard_from_hand", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
			Options: hand, ChooseMin: 1, ChooseMax: 1}))
	for i := range 7 {
		v.Battlefield.Cards = append(v.Battlefield.Cards, land(cardID(100+i), 0))
	}
	in := input(0, v,
		choiceMove(t, 0, "rot", "discard Hydra", map[string]any{"card_ids": []string{hydra.InstanceID}}),
		choiceMove(t, 0, "rot", "discard Bear", map[string]any{"card_ids": []string{bear.InstanceID}}))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "discard Bear" {
		t.Errorf("chose %q, want the Bear", got)
	}
	if got := chose(t, in, decide(t, xAtZero(), in)); got != "discard Hydra" {
		t.Errorf("with the switch off chose %q; the test shows no difference", got)
	}
}
