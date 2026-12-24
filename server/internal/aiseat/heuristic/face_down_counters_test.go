package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// face_down_counters_test.go is #7635's Config.PriceTurnedUpCounters.

const (
	hydraDown = "Cast Hooded Hydra (Morph — cast face down {3})"
	bearsUp   = "Cast Runeclaw Bear"
)

// hoodedHydraTable is a bot with three open lands, held lands in hand, Hooded
// Hydra to cast face down for {3} and a vanilla 3/3 for the same mana.
func hoodedHydraTable(t *testing.T, held int, counters bool) aiseat.Input {
	t.Helper()
	hydra := creature(cardID(1), 0, "Hooded Hydra", 0, 0)
	hydra.ManaCost = "{X}{G}{G}"
	hydra.Purpose = &protocol.PurposeView{EntryCounters: &[]protocol.EntryCounterView{{Kind: "+1/+1", AmountIsX: true}}}
	hydra.AlternativeCosts = []protocol.AlternativeCostView{{
		Key: "morph", Label: "Morph — cast face down {3}", ManaCost: "{3}", XLockedAtZero: true, TurnUpCost: "{3}{G}{G}",
	}}
	if counters {
		hydra.Purpose.TurnedFaceUp = &protocol.PurposeView{EntryCounters: &[]protocol.EntryCounterView{{Kind: "+1/+1", Amount: 5}}}
	}
	bear := creature(cardID(2), 0, "Runeclaw Bear", 3, 3)
	bear.ManaCost = "{3}"
	hand := []protocol.CardView{hydra, bear}
	hand = append(hand, manaLands(held, 0, 200)...)
	up := castMove(t, 0, bear.InstanceID, bearsUp)
	up.Cost = &legal.MoveCost{Mana: "{3}"}
	down := legal.Move{
		Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast, Label: hydraDown,
		Source: uuid.MustParse(hydra.InstanceID), Cost: &legal.MoveCost{Mana: "{3}"},
		Params: mustJSON(t, map[string]any{"instance_id": hydra.InstanceID, "from_zone": "hand", "alternative_cost": "morph"}),
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)},
		withBattlefield(manaLands(3, 0, 100)...), withTurn(3, 0, "postcombat_main"))
	return input(0, v, passMove(0), up, down)
}

func TestFaceDownCastCountsItsTurnedUpCounters(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	cfg.PriceTurnedUpCounters = false
	off := heuristic.NewWithConfig(cfg)
	for _, tc := range []struct {
		name     string
		held     int
		counters bool
		want     string
	}{
		{"two lands in hand reach the morph cost", 2, true, hydraDown},
		{"one land in hand does not", 1, true, bearsUp},
		{"a card that declares no counters", 2, false, bearsUp},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := hoodedHydraTable(t, tc.held, tc.counters)
			if got := chose(t, in, decide(t, heuristic.New(), in)); got != tc.want {
				t.Errorf("chose %q, want %q", got, tc.want)
			}
			if got := chose(t, in, decide(t, off, in)); got != bearsUp {
				t.Errorf("with the switch off chose %q, want %q: the test shows nothing", got, bearsUp)
			}
		})
	}
}
