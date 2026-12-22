package heuristic

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// computed_mana_internal_test.go is #7249: an assembled Tron, whose rows
// carry only produces_now, counts seven mana sources with
// Config.ReadComputedMana and three without (an empty produced reads as
// one mana, manaAmount's guess for a derived row), and the view the policy was
// handed is not written.

func tronPiece(name, sub, now string) protocol.CardView {
	return protocol.CardView{
		Name:     name,
		TypeLine: "Land — Urza's " + sub,
		ManaAbilities: []protocol.ManaAbilityView{{
			TapCost:     true,
			Label:       "Add {C}, or more with the other two",
			ProducesNow: now,
		}},
	}
}

func TestAnAssembledTronCountsSevenSources(t *testing.T) {
	me := uuid.New()
	v := planSeatView(me, []protocol.CardView{
		tronPiece("Urza's Tower", "Tower", "{C}{C}{C}"),
		tronPiece("Urza's Mine", "Mine", "{C}{C}"),
		tronPiece("Urza's Power Plant", "Power-Plant", "{C}{C}"),
	})
	on := New()
	if got := on.newState(aiseat.Input{Seat: me, View: v}).manaSources(); got != 7 {
		t.Errorf("ReadComputedMana on: manaSources = %d, want 7", got)
	}
	cfg := DefaultConfig()
	cfg.ReadComputedMana = false
	if got := NewWithConfig(cfg).newState(aiseat.Input{Seat: me, View: v}).manaSources(); got != 3 {
		t.Errorf("ReadComputedMana off: manaSources = %d, want 3 (one a piece)", got)
	}
	for _, c := range v.Battlefield.Cards {
		if c.ManaAbilities[0].Produced != "" {
			t.Errorf("%s: the policy wrote produced %q into the caller's view", c.Name, c.ManaAbilities[0].Produced)
		}
	}
}
