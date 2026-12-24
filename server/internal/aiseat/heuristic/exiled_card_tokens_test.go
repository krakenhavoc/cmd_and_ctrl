package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// exiled_card_tokens_test.go: #6665, judged-8dc05ac1-1055-s1. Currency
// Converter with a nonland card exiled under it looted for {2} instead of
// making its 2/2 for free.

const (
	converterLoot  = "{2}, {T}: Draw a card, then discard a card."
	converterToken = "{T}: Put a card exiled with this artifact into its owner's graveyard. If it's a land card, create a Treasure token. If it's a nonland card, create a 2/2 black Rogue creature token."
)

// converterTable is seat 0 in its main phase with two lands, a Currency
// Converter and `under` exiled with it. The three moves are the pass, the
// loot and the token.
func converterTable(t *testing.T, under protocol.CardView) aiseat.Input {
	t.Helper()
	converter := artifact(cardID(1), 0, "Currency Converter")
	converter.ManaAbilities = nil
	converter.ActivatedAbilities = []protocol.ActivatedAbilityView{
		{Index: 0, Ref: "own:0", Label: converterLoot, TapCost: true, ManaCost: "{2}",
			Purpose: &protocol.PurposeView{Draws: 1, Discards: 1, Answers: &[]string{"value"}}},
		{Index: 1, Ref: "own:1", Label: converterToken, TapCost: true,
			Purpose: &protocol.PurposeView{Answers: &[]string{"makes_blocker"}, NeedsExiledCard: true, ExiledCardForToken: true}},
	}
	under.ExiledWith = cardID(1)
	v := newView([]protocol.PlayerView{newSeat(0, withHandCount(3)), newSeat(1)},
		withBattlefield(converter, land(cardID(10), 0), land(cardID(11), 0)),
		withExile(under), withTurn(6, 0, "precombat_main"))
	return input(0, v, passMove(0),
		activate(t, 0, cardID(1), "Currency Converter: "+converterLoot, map[string]any{"ability_index": 0}),
		activate(t, 0, cardID(1), "Currency Converter: "+converterToken, map[string]any{"ability_index": 1}))
}

// tokenRowValue is what cfg gives the token row, read off its trace.
func tokenRowValue(t *testing.T, cfg heuristic.Config, in aiseat.Input) float64 {
	t.Helper()
	_, tr, err := heuristic.NewWithConfig(cfg).DecideTraced(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range tr.Candidates {
		if c.Index == 2 {
			return c.Value
		}
	}
	t.Fatal("the token row was not priced")
	return 0
}

func TestAConverterRowIsWorthItsToken(t *testing.T) {
	off := heuristic.DefaultConfig()
	off.PriceExiledCardTokens = false
	in := converterTable(t, creature(cardID(20), 0, "Big Wurm", 6, 6))
	body, flat := tokenRowValue(t, heuristic.DefaultConfig(), in), tokenRowValue(t, off, in)
	if body <= flat {
		t.Errorf("a nonland card makes a 2/2: %.2f with the switch, %.2f without; want more", body, flat)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Currency Converter: "+converterToken {
		t.Errorf("chose %q, want the free 2/2", got)
	}
	treasure := tokenRowValue(t, heuristic.DefaultConfig(), converterTable(t, land(cardID(20), 0)))
	if treasure >= body {
		t.Errorf("a land card makes a Treasure (%.2f), worth less than the 2/2 (%.2f)", treasure, body)
	}
}
