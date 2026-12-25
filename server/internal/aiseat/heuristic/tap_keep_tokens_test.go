package heuristic_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #7935 (data73, seed 7307509, turn 6): Krenko, Mob Boss at 7 life with
// two other Goblins, against Quakestrider Ceratops, Ghalta and two
// Druids of the Cowl. Its {T} makes three Goblins and taps one, so the
// tapped-blocker charge must count the three it leaves at home.

// tapKeepKrenko is Krenko as the view sends it: a {T} row that makes a
// Goblin for each Goblin the bot controls.
func tapKeepKrenko(id string) protocol.CardView {
	c := krenkoMob(id, 0)
	c.ActivatedAbilities[0].TapCost = true
	return c
}

// tapKeepRank prices row 0 of src and passing for seat 0 at 7 life in its
// own precombat main phase, with `mine` beside src and data73's
// opposing board.
func tapKeepRank(t *testing.T, cfg heuristic.Config, src protocol.CardView, mine ...protocol.CardView) (act, pass float64) {
	t.Helper()
	bf := append([]protocol.CardView{src}, mine...)
	for i := range 5 {
		bf = append(bf, land(cardID(40+i), 0))
	}
	bf = append(bf,
		creature(cardID(80), 1, "Quakestrider Ceratops", 12, 8),
		creature(cardID(81), 1, "Ghalta, Primal Hunger", 12, 12),
		creature(cardID(82), 1, "Druid of the Cowl", 1, 3),
		creature(cardID(83), 1, "Druid of the Cowl", 1, 3))
	v := newView([]protocol.PlayerView{newSeat(0, withLife(7)), newSeat(1)},
		withBattlefield(bf...), withTurn(6, 0, "precombat_main"))
	m := legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: src.Name + ": " + src.ActivatedAbilities[0].Label, Source: uuid.MustParse(src.InstanceID),
		Params: mustJSON(t, map[string]any{"source_card_id": src.InstanceID, "ability_index": 0}),
	}
	vals := map[int]float64{}
	for _, r := range heuristic.NewWithConfig(cfg).Rank(context.Background(), input(0, v, passMove(0), m)) {
		vals[r.Index] = r.Value
	}
	return vals[1], vals[0]
}

func TestTapKeepCountsTheTokensItMakes(t *testing.T) {
	on := heuristic.DefaultConfig()
	off := on
	off.TapKeepCountsTokens = false
	mine := goblins(60, 2, 0)

	a, pass := tapKeepRank(t, on, tapKeepKrenko(cardID(1)), mine...)
	if a <= pass || a <= on.PassThreshold {
		t.Errorf("Krenko making three Goblins at 7 life: %.2f against pass %.2f, want it activated", a, pass)
	}
	ao, passo := tapKeepRank(t, off, tapKeepKrenko(cardID(1)), mine...)
	if ao >= passo {
		t.Errorf("TapKeepCountsTokens off: Krenko %.2f against pass %.2f, want the old blocker charge to keep it home", ao, passo)
	}
}

// A {T} row that makes no token keeps its charge: tapping the bot's
// blocker for a card at 7 life is priced the same with the switch on.
func TestTapKeepTokensLeavesOtherTapsAlone(t *testing.T) {
	on := heuristic.DefaultConfig()
	off := on
	off.TapKeepCountsTokens = false
	looter := creature(cardID(1), 0, "Merfolk Looter", 1, 1)
	looter.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Ref: "own:0", Label: "{T}: Draw a card, then discard a card.", TapCost: true,
		Purpose: &protocol.PurposeView{Draws: 1, Discards: 1},
	}}
	mine := goblins(60, 2, 0)
	a, _ := tapKeepRank(t, on, looter, mine...)
	ao, _ := tapKeepRank(t, off, looter, mine...)
	if a != ao {
		t.Errorf("a loot's tap: %.2f with TapKeepCountsTokens, %.2f without, want the same", a, ao)
	}
}
