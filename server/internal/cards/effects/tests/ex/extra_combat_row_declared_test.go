package testsex

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestAggravatedAssaultDeclaresItsCombat (#8300): the row's added combat,
// and that every creature its controller controls, untapped by it, can
// attack there, so the bot prices the activation by those attacks.
func TestAggravatedAssaultDeclaresItsCombat(t *testing.T) {
	s, ok := effects.Lookup("20129459-a386-41eb-899d-1aede3427300")
	if !ok || len(s.Activated) != 1 {
		t.Fatal("Aggravated Assault is not in the catalog with its one row")
	}
	if p := s.Activated[0].Purpose; p.ExtraCombat != 1 || p.ExtraCombatAttackers != game.ExtraCombatUntapped {
		t.Errorf("Aggravated Assault's row declares %+v, want one added combat for every untapped creature", p)
	}
}

// TestSeizeTheDayDeclaresItsCombat (#8300): the spell's added combat, and
// that its one target and the untapped creatures attack there.
func TestSeizeTheDayDeclaresItsCombat(t *testing.T) {
	s, ok := effects.Lookup("2a6abd59-e448-46f1-9af8-bb9040645971")
	if !ok {
		t.Fatal("Seize the Day is not in the catalog")
	}
	if p := s.Purpose; p.ExtraCombat != 1 || p.ExtraCombatAttackers != game.ExtraCombatOneTarget {
		t.Errorf("Seize the Day declares %+v, want one added combat for its target and the untapped creatures", p)
	}
}
