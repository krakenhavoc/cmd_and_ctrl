package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// entered_counters_test.go is #6715's Config.PriceEnteredCounters
// (judged-1a511956-1086-s3): Oran-Rief, the Vastwood was tapped with no
// green creature entered that turn.

const oranRiefLabel = "{T}: Put a +1/+1 counter on each green creature that entered this turn."

func oranRiefWindow(t *testing.T, sick bool) (protocol.GameView, []legal.Move) {
	oran := manaLand(cardID(1), 0, "Oran-Rief, the Vastwood", "Land", "{G}")
	oran.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: oranRiefLabel, TapCost: true,
		Purpose: &protocol.PurposeView{Answers: &[]string{"pump"}}}}
	elf := creature(cardID(2), 0, "Elf", 2, 2, func(c *protocol.CardView) {
		c.Colors = []string{"G"}
		c.SummoningSick = sick
	})
	moves := []legal.Move{passMove(0), activateMove(t, 0, cardID(1), "Oran-Rief, the Vastwood: "+oranRiefLabel, nil)}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(append(forests(4, 20), oran, elf)...), withTurn(9, 0, "precombat_main"))
	return v, moves
}

func TestOranRiefWithNothingEnteredIsBelowPassing(t *testing.T) {
	v, moves := oranRiefWindow(t, false)
	if got := valueOf(t, heuristic.New(), v, 1, moves...); got >= 0 {
		t.Errorf("Oran-Rief with no green creature entered this turn scored %.2f, want below passing", got)
	}
	c := heuristic.DefaultConfig()
	c.PriceEnteredCounters = false
	if got := valueOf(t, heuristic.NewWithConfig(c), v, 1, moves...); got <= 0 {
		t.Errorf("with PriceEnteredCounters off it scored %.2f; the test no longer shows the difference", got)
	}
}

func TestOranRiefCountsTheGreenCreatureThatEntered(t *testing.T) {
	v, moves := oranRiefWindow(t, true)
	if got := valueOf(t, heuristic.New(), v, 1, moves...); got < 1 {
		t.Errorf("Oran-Rief with a green creature entered this turn scored %.2f, want its counter's worth", got)
	}
}
