package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #9419: a devourer whose upkeep makes a token for each of its +1/+1
// counters eats creatures the counters' size alone is not worth.
func TestDevourCountsTheTokensItsCountersMake(t *testing.T) {
	saprolings := &protocol.PurposeView{Fires: "your_upkeep", TokensCounted: "source_plus_one_counters", CreatureTokenPower: 1, CreatureTokenToughness: 1}
	wolves := []protocol.CardView{token(cardID(1), 2, 2), token(cardID(2), 2, 2)}
	big := creature(cardID(3), 0, "Craw Wurm", 6, 4)
	boss := creature(cardID(4), 0, "Commander", 1, 1, commander())
	fodder := append(append([]protocol.CardView{}, wolves...), big, boss)
	for _, tc := range []struct {
		name    string
		purpose *protocol.PurposeView
		off     bool
		want    string
	}{
		{"Mycoloth eats the Wolves and nothing dearer", saprolings, false, devourLabel(wolves...)},
		{"with the switch off it eats nothing", saprolings, true, devourLabel()},
		{"a devourer with no such row eats nothing", nil, false, devourLabel()},
		{"nor one whose upkeep doesn't count them", &protocol.PurposeView{Fires: "your_upkeep", Tokens: 1, CreatureTokens: 1}, false, devourLabel()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			eater := creature(cardID(9), 0, "Mycoloth", 4, 4)
			eater.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "create a Saproling for each +1/+1 counter on it", Purpose: tc.purpose}}
			v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
				withBattlefield(fodder...), withStack(eater),
				withChoice(protocol.PendingChoiceView{ID: devourChoiceID, Kind: "entry_sacrifice", Chooser: seatID(0).String(),
					Source: eater.InstanceID, Options: fodder, ChooseMax: len(fodder), Devour: 2}))
			in := input(0, v, devourSubsets(t, fodder)...)
			cfg := heuristic.DefaultConfig()
			cfg.DevourCountsCounterRows = !tc.off
			if got := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); got != tc.want {
				t.Errorf("chose %q, want %q", got, tc.want)
			}
		})
	}
}
