package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestAllOutAssaultDeclaresItsCombat (#8300): the enters row's added
// combat crosses as an enters row with Resurgence's vigilant shape (the
// creatures that attack in it untap as they attack), so the bot prices
// the enchantment's cast by those attacks. The anthem rows declare none.
func TestAllOutAssaultDeclaresItsCombat(t *testing.T) {
	rows := game.AbilityRowsOf(game.Card{InstanceID: uuid.New(), OracleID: "de8c0e2d-3207-4bc6-83ef-91e33b26a981", Name: "All-Out Assault"})
	n := 0
	for _, r := range rows {
		if r.Purpose.ExtraCombat == 0 {
			continue
		}
		n++
		if r.Kind != game.AbilityRowTriggered || !r.Enters {
			t.Errorf("the row declaring the combat is %s, enters %v; want an enters trigger", r.Kind, r.Enters)
		}
		if r.Purpose.ExtraCombat != 1 || r.Purpose.ExtraCombatAttackers != game.ExtraCombatVigilant {
			t.Errorf("All-Out Assault's enters row declares %+v, want one added combat, vigilant", r.Purpose)
		}
	}
	if n != 1 {
		t.Fatalf("%d of All-Out Assault's %d rows declare an added combat, want 1", n, len(rows))
	}
}
