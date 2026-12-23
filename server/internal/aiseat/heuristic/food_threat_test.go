package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// food_threat_test.go is Config.FoodReadsThreat (#7475, judged45's
// judged-2eadc212-1765-s2): at 12 life against a 28-power board the bot
// took a Treasure it had nothing to spend on over a Food.

// foodChoiceAt is Tireless Provisioner's choice at `life`, with seat 1's
// creatures of the given powers (a defender among them if defender).
func foodChoiceAt(t *testing.T, life int, defender bool, powers ...int) protocol.GameView {
	t.Helper()
	src := creature(cardID(9), 0, "Tireless Provisioner", 3, 2)
	board := []protocol.CardView{src}
	for i, p := range powers {
		c := creature(cardID(20+i), 1, "Attacker", p, p)
		if defender {
			c.Abilities = append(c.Abilities, "Defender")
		}
		board = append(board, c)
	}
	return newView([]protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1, withLife(30))},
		withBattlefield(board...),
		withTurn(10, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "tok", Kind: "option_pick", Chooser: seatID(0).String(), Source: src.InstanceID,
			Reason:      "Tireless Provisioner — create a Food token or a Treasure token",
			PickOptions: []protocol.PickOptionView{{Label: "Create a Treasure token"}, {Label: "Create a Food token"}},
		}))
}

func foodChoice(t *testing.T, pol *heuristic.Policy, v protocol.GameView) string {
	t.Helper()
	in := input(0, v,
		choiceMove(t, 0, "tok", "treasure", map[string]any{"option_index": 0}),
		choiceMove(t, 0, "tok", "food", map[string]any{"option_index": 1}),
	)
	return chose(t, in, decide(t, pol, in))
}

func foodLifeNow() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.FoodReadsThreat = false
	return heuristic.NewWithConfig(cfg)
}

func TestFoodAgainstABoardThatThreatensLethal(t *testing.T) {
	v := foodChoiceAt(t, 12, false, 5, 5, 5, 3, 3, 2, 2, 2, 1)
	if got := foodChoice(t, heuristic.New(), v); got != "food" {
		t.Errorf("at 12 life against 28 power the heuristic chose %q, want the Food", got)
	}
	if got := foodChoice(t, foodLifeNow(), v); got != "treasure" {
		t.Errorf("with FoodReadsThreat off it chose %q, want the Treasure it took in judged45", got)
	}
}

// A small board, or one of defenders, leaves the bot at a healthy life:
// the Treasure stays the pick.
func TestTreasureWhenTheBoardIsNoThreat(t *testing.T) {
	if got := foodChoice(t, heuristic.New(), foodChoiceAt(t, 30, false, 2, 2)); got != "treasure" {
		t.Errorf("at 30 life against 4 power the heuristic chose %q, want the Treasure", got)
	}
	if got := foodChoice(t, heuristic.New(), foodChoiceAt(t, 12, true, 5, 5, 5, 5)); got != "treasure" {
		t.Errorf("against four defenders the heuristic chose %q, want the Treasure", got)
	}
}

func TestFoodReadsThreatIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().FoodReadsThreat {
		t.Error("DefaultConfig has FoodReadsThreat off")
	}
	if heuristic.BaselineConfig().FoodReadsThreat {
		t.Error("BaselineConfig has FoodReadsThreat on")
	}
}
