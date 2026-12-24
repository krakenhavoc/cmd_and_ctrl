package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #7912: Garruk, Primal Hunter's −6 ("Create a 6/6 green Wurm creature
// token for each land you control") declared nothing and was priced at
// the flat activation less its loyalty, so in bot68's games it was on
// offer for three turns at up to 8 loyalty and never fired. With eight
// lands it is now taken over the +1's single Beast; with the switch off
// it is not.
func TestGarrukFiresItsWurmsByTheLands(t *testing.T) {
	const (
		plus  = "+1: Create a 3/3 green Beast creature token."
		ultra = "−6: Create a 6/6 green Wurm creature token for each land you control."
	)
	board := func() aiseat.Input {
		garruk := protocol.CardView{
			InstanceID: cardID(1), Name: "Garruk, Primal Hunter", TypeLine: "Legendary Planeswalker — Garruk",
			ManaCost: "{2}{G}{G}{G}", Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true,
			Counters: map[string]int{"loyalty": 8},
			ActivatedAbilities: []protocol.ActivatedAbilityView{
				{Index: 0, Label: plus, Purpose: &protocol.PurposeView{Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 3, CreatureTokenToughness: 3}},
				{Index: 1, Label: ultra, Purpose: &protocol.PurposeView{TokensCounted: "lands_you_control", CreatureTokenPower: 6, CreatureTokenToughness: 6}},
			},
		}
		v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
			withBattlefield(append(forests(8, 40), garruk)...), withTurn(9, 0, "precombat_main"))
		v.Turn.PriorityHolder = 0
		wurms := activateMove(t, 0, cardID(1), "Garruk, Primal Hunter: "+ultra, &legal.MoveCost{Loyalty: -6})
		wurms.Params = mustJSON(t, map[string]any{"source_card_id": cardID(1), "ability_index": 1})
		return input(0, v, passMove(0),
			activateMove(t, 0, cardID(1), "Garruk, Primal Hunter: "+plus, &legal.MoveCost{Loyalty: 1}), wurms)
	}
	in := board()
	d := decide(t, heuristic.New(), in)
	t.Logf("chose %q (%s); the Wurms %.2f", in.Moves[d.Index].Label, d.Reason, rankValue(t, heuristic.New(), in, in.Moves[2].Label))
	if d.Index != 2 {
		t.Errorf("eight lands: chose %q (%s), want the Wurms", in.Moves[d.Index].Label, d.Reason)
	}
	cfg := heuristic.DefaultConfig()
	cfg.PriceLandCountedTokens = false
	if d := decide(t, heuristic.NewWithConfig(cfg), in); d.Index == 2 {
		t.Errorf("switch off: chose the Wurms (%s), want them unpriced", d.Reason)
	}
}
