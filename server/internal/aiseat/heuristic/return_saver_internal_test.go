package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestReturnPricesSaver (#6699): a returned creature whose {T} row saves a
// creature adds returnSaverShare of the bot's best creature it can protect,
// and nothing when there is none, a saver is already out, the cost is more
// than {T}, or the switch is off.
func TestReturnPricesSaver(t *testing.T) {
	protect := func(cost string) protocol.AbilityRowView {
		return protocol.AbilityRowView{Kind: "activated", Label: cost + ": Target creature you control gains protection from the color of your choice until end of turn.",
			Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{UntilEndOfTurn: targetBenefit, Pump: &protocol.PumpView{Keywords: []string{"protection"}}}}}}
	}
	mother := func(cost string) *protocol.CardView {
		return &protocol.CardView{InstanceID: "mother", Name: "mother", Owner: "me", TypeLine: "Creature — Human Cleric", ManaCost: "{W}", Power: 1, Toughness: 1,
			AbilityRows: []protocol.AbilityRowView{protect(cost)}}
	}
	creature := func(id string, size int) protocol.CardView {
		return protocol.CardView{InstanceID: id, Name: id, Owner: "me", Controller: "me", TypeLine: "Creature — Giant", Power: size, Toughness: size}
	}
	titan := creature("titan", 6)
	hexproof := creature("hex", 8)
	hexproof.Abilities = []string{"hexproof"}
	saverOut := creature("giver", 1)
	saverOut.ActivatedAbilities = []protocol.ActivatedAbilityView{{TapCost: true, Purpose: protect("{T}").Purpose}}
	cfg := DefaultConfig()
	off := cfg
	off.ReturnPricesSaver = false
	for _, tc := range []struct {
		name   string
		card   *protocol.CardView
		board  []protocol.CardView
		opps   []*SeatEval
		cfg    Config
		worthy string // the creature it protects, "" for none
	}{
		{name: "protects the titan", card: mother("{T}"), board: []protocol.CardView{titan, hexproof}, opps: []*SeatEval{{}}, cfg: cfg, worthy: "titan"},
		{name: "nothing to protect", card: mother("{T}"), board: []protocol.CardView{hexproof}, opps: []*SeatEval{{}}, cfg: cfg},
		{name: "a saver already out", card: mother("{T}"), board: []protocol.CardView{titan, saverOut}, opps: []*SeatEval{{}}, cfg: cfg},
		{name: "a mana cost too", card: mother("{1}, {T}"), board: []protocol.CardView{titan}, opps: []*SeatEval{{}}, cfg: cfg},
		{name: "no opponent", card: mother("{T}"), board: []protocol.CardView{titan}, cfg: cfg},
		{name: "switch off", card: mother("{T}"), board: []protocol.CardView{titan}, opps: []*SeatEval{{}}, cfg: off},
	} {
		st := &state{me: "me", w: cfg.Weights, opps: tc.opps, bf: map[string]*protocol.CardView{}}
		st.view = &protocol.GameView{Seats: []protocol.PlayerView{{ID: "me"}}}
		st.seat = &st.view.Seats[0]
		st.view.Battlefield.Cards = tc.board
		want := 0.0
		for i := range tc.board {
			if tc.board[i].InstanceID == tc.worthy {
				want = returnSaverShare * st.w.permanentValue(&tc.board[i])
			}
		}
		if got := NewWithConfig(tc.cfg).returnedSaverValue(st, tc.card); got != want {
			t.Errorf("%s: %v, want %v", tc.name, got, want)
		}
	}
}
