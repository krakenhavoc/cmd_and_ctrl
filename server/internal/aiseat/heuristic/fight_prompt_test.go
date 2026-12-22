package heuristic

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
)

// fight_prompt_test.go covers #6763's two judged windows:
// Config.PriceFightPrompts (fight_prompt.go) and
// Config.PriceExileTokenCounter (mana_sink.go).

func topLabel(t *testing.T, cfg Config, in aiseat.Input) string {
	t.Helper()
	r := NewWithConfig(cfg).Rank(context.Background(), in)
	if len(r) == 0 {
		t.Fatal("no ranking")
	}
	return in.Moves[r[0].Index].Label
}

// TestFightPromptDeclinesAFightThatOnlyLoses pins
// judged-e2dc5484-884-s0: Valgavoth (5/5, attacking unblockably in the
// air) is asked to fight the 10/8 Grothama. It would die and Grothama
// would live.
func TestFightPromptDeclinesAFightThatOnlyLoses(t *testing.T) {
	in := loadStrengthPosition(t, "judged-e2dc5484-884-s0")
	if got := topLabel(t, DefaultConfig(), in); !strings.HasSuffix(got, ": no") {
		t.Errorf("on: chose %q, want the decline", got)
	}
	off := DefaultConfig()
	off.PriceFightPrompts = false
	if got := topLabel(t, off, in); !strings.HasSuffix(got, ": yes") {
		t.Errorf("off: chose %q, want the old yes", got)
	}
}

// TestFightPromptTakesAFightItWins is the guard: with Grothama cut to
// a 3/3, Valgavoth kills it and lives, so the yes stands.
func TestFightPromptTakesAFightItWins(t *testing.T) {
	in := loadStrengthPosition(t, "judged-e2dc5484-884-s0")
	found := false
	for i := range in.View.Battlefield.Cards {
		c := &in.View.Battlefield.Cards[i]
		if c.Name == "Grothama, All-Devouring" {
			c.Power, c.Toughness = 3, 3
			found = true
		}
	}
	if !found {
		t.Fatal("no Grothama on the battlefield")
	}
	if got := topLabel(t, DefaultConfig(), in); !strings.HasSuffix(got, ": yes") {
		t.Errorf("chose %q, want the fight Valgavoth wins", got)
	}
}

// TestSummonersSendingExilesABigCardForTheCounter pins
// judged-031e12fe-1316-s2: an opponent's Grothama (mana value 5) or
// Kykar (4) gives the Spirit its +1/+1 counter; Llanowar Loamspeaker
// (2) does not.
func TestSummonersSendingExilesABigCardForTheCounter(t *testing.T) {
	in := loadStrengthPosition(t, "judged-031e12fe-1316-s2")
	got := topLabel(t, DefaultConfig(), in)
	if !strings.HasSuffix(got, "Grothama, All-Devouring") && !strings.HasSuffix(got, "Kykar, Wind's Fury") {
		t.Errorf("on: chose %q, want Grothama or Kykar", got)
	}
	off := DefaultConfig()
	off.PriceExileTokenCounter = false
	if got := topLabel(t, off, in); strings.HasSuffix(got, "Grothama, All-Devouring") || strings.HasSuffix(got, "Kykar, Wind's Fury") {
		t.Errorf("off: chose %q, want the old pick", got)
	}
}

func TestFightPromptSwitchesAreOnOnlyInDefaultConfig(t *testing.T) {
	on, off := DefaultConfig(), BaselineConfig()
	if !on.PriceFightPrompts || !on.PriceExileTokenCounter {
		t.Error("DefaultConfig: a #6763 switch is off")
	}
	if off.PriceFightPrompts || off.PriceExileTokenCounter {
		t.Error("BaselineConfig: a #6763 switch is on")
	}
}
