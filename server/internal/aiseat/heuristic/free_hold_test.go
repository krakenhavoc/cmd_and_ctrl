package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// free_hold_test.go is Config.HoldTakesCheapestCast (#8230): held removal the bot
// may cast without paying its mana cost (Deadly Rollick beside the bot's
// commander) keeps no mana open. On seed 12100201 (dimir-ninjas, turn 8)
// the bot passed over Wan Shi Tong and Mind Stone to "hold up 4 mana" for
// a Deadly Rollick it could cast for free, then discarded Mind Stone to
// hand size.

func TestAFreeHeldRemovalKeepsNoMana(t *testing.T) {
	in := graspTable(t, "Falkenrath Noble", "{3}{B}")
	// The enumerator's free cast: the same card and pick, an alternative
	// cost that charges {0} (legal.MoveCost.Mana).
	free := castMove(t, 0, cardID(20), "Grasp Torbran for free", cardTarget(cardID(1)))
	free.Params = mustJSON(t, map[string]any{"instance_id": cardID(20), "from_zone": "hand", "alternative_cost": "free",
		"targets": []map[string]string{cardTarget(cardID(1))}})
	free.Cost = &legal.MoveCost{Mana: "{0}"}
	free.Source = uuid.MustParse(cardID(20))
	in.Moves = append(in.Moves, free)
	for _, on := range []bool{false, true} {
		cfg := heuristic.DefaultConfig()
		cfg.HoldTakesCheapestCast = on
		want := "Pass priority"
		if on {
			want = "Cast Falkenrath Noble"
		}
		if got := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); got != want {
			t.Errorf("HoldTakesCheapestCast %v: chose %q, want %q", on, got, want)
		}
	}
}

func TestHoldTakesCheapestCastIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().HoldTakesCheapestCast || heuristic.BaselineConfig().HoldTakesCheapestCast {
		t.Error("HoldTakesCheapestCast is on in DefaultConfig and off in BaselineConfig")
	}
}
