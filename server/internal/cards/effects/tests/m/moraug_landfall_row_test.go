package testsm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #8300: a landfall row is marked (game.AbilityRow.Landfall), read off
// the entry filter the row declares, and Moraug, Fury of Akoum's declares
// the combat it adds with every creature untapped, so the bot casts it
// before the land drop.
func TestLandfallRowsAreMarked(t *testing.T) {
	for _, tc := range []struct {
		name, oracle string
		landfall     int
	}{
		{"Moraug, Fury of Akoum", "6288c0cb-cf32-4ae9-abf0-104ec71654fa", 1},
		{"Lotus Cobra", "8ad91f64-ccab-4edc-bd54-b2ee9267d614", 1},
		// An attack trigger that adds a combat is no landfall row.
		{"Hellkite Charger", "d4f28a4b-d821-4132-bdec-4c528318f8e2", 0},
	} {
		rows := game.AbilityRowsOf(game.Card{InstanceID: uuid.New(), OracleID: tc.oracle, Name: tc.name})
		if len(rows) == 0 {
			t.Fatalf("%s has no ability rows", tc.name)
		}
		n := 0
		for _, r := range rows {
			if r.Landfall {
				n++
			}
		}
		if n != tc.landfall {
			t.Errorf("%s: %d rows marked landfall, want %d", tc.name, n, tc.landfall)
		}
	}
}

func TestMoraugLandfallDeclaresAnUntappedCombat(t *testing.T) {
	for _, r := range game.AbilityRowsOf(game.Card{InstanceID: uuid.New(), OracleID: "6288c0cb-cf32-4ae9-abf0-104ec71654fa", Name: "Moraug, Fury of Akoum"}) {
		if !r.Landfall {
			continue
		}
		if r.Purpose.ExtraCombat != 1 || r.Purpose.ExtraCombatAttackers != game.ExtraCombatUntapped {
			t.Errorf("Moraug's landfall row declares %+v, want ExtraCombat 1 with every creature untapped", r.Purpose)
		}
		return
	}
	t.Fatal("Moraug has no landfall row")
}
