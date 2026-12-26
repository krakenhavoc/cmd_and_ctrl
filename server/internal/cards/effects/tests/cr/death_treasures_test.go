package testscr

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// death_treasures_test.go is judged84: the untapped Treasures a death
// payoff row is sure to make each time it resolves, read off the row's
// Effect as #7871's enters count is, for the heuristic's clamp-first rule
// (Skullclamp's kill beside Pitiless Plunderer pays for the next cast).
func TestDeathTreasuresOfCatalogRows(t *testing.T) {
	want := map[string]int{
		"Pitiless Plunderer": 1,
		"Zulaport Cutthroat": 0,
		"Blood Artist":       0,
	}
	for _, spec := range effects.All() {
		def := effects.LookupDef(spec.OracleID)
		if def == nil {
			continue
		}
		n := 0
		for _, row := range def.Triggered {
			if row.DeathTreasures > 0 {
				t.Logf("%s: %d (%s)", spec.Name, row.DeathTreasures, row.Key)
			}
			n += row.DeathTreasures
		}
		if w, ok := want[spec.Name]; ok {
			delete(want, spec.Name)
			if n != w {
				t.Errorf("%s: death_treasures %d, want %d", spec.Name, n, w)
			}
		}
	}
	for name := range want {
		t.Errorf("%s is not in the catalog", name)
	}
}

// Only a declared death payoff is read, and one that asks is not sure.
func TestDeathTreasuresOfAProbeRow(t *testing.T) {
	row := func(p game.Purpose) game.TriggeredAbility {
		return effects.TriggerWithPurpose(effects.On(game.EventLTB, func(game.Event, *game.Card, game.Characteristic, *game.Game) bool { return true },
			"Probe — create a Treasure", effects.Do(effects.CreateToken{Template: effects.TreasureToken(), N: 1})), p)
	}
	payoff := game.Purpose{Tokens: 1, DeathPayoff: true}
	if got := effects.DeathTreasuresOf(row(payoff)); got != 1 {
		t.Fatalf("the death payoff makes %d, want 1", got)
	}
	for name, r := range map[string]game.TriggeredAbility{
		"no death payoff": row(game.Purpose{Tokens: 1}),
		"optional":        effects.Optional(row(payoff), "Create a Treasure?"),
	} {
		if got := effects.DeathTreasuresOf(r); got != 0 {
			t.Errorf("%s: %d, want 0", name, got)
		}
	}
}
