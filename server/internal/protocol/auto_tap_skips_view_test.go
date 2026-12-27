package protocol

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #8121: auto_tap_skips is on the rows the auto-tapper never plans, an
// opaque rider's (Hourglass of the Lost) and an exert's, and not on a plain
// row, a painland's or one that exiles its source.
func TestManaAbilityViewMarksTheRowsAutoPayNeverPlans(t *testing.T) {
	g := buildActiveGame(t)
	owner := g.Seats[0].ID
	id := uuid.New()
	noop := func(*game.Game, uuid.UUID, uuid.UUID) error { return nil }
	g.Battlefield.PushTop(game.Card{
		InstanceID: id,
		Name:       "Rider Test Rock",
		TypeLine:   "Artifact",
		OracleID:   "00000000-0000-0000-0000-0000000081a1",
		Owner:      owner,
		Controller: owner,
		ManaAbilities: []game.ManaAbilityShape{
			{TapCost: true, Produced: "{C}", Label: "Add {C}"},
			{TapCost: true, Produced: "{W}", Label: "Add {W}. Put a time counter on this artifact.", Rider: noop},
			{TapCost: true, Produced: "{R}", Label: "Add {R}. This deals 1 damage to you.", Rider: noop, RiderSelfDamage: 1},
			{TapCost: true, ExertCost: true, Produced: "{G}", Label: "Add {G}"},
			{TapCost: true, ExileSelf: true, Produced: "{U}", Label: "Add {U}"},
		},
	})
	g.BumpLayerVersionForTest()

	rows := vehicleView(t, g, id).ManaAbilities
	want := []bool{false, true, false, true, false}
	if len(rows) != len(want) {
		t.Fatalf("mana abilities: %d, want %d", len(rows), len(want))
	}
	for i := range want {
		if rows[i].AutoTapSkips != want[i] {
			t.Errorf("row %d (%s): auto_tap_skips %v, want %v", i, rows[i].Label, rows[i].AutoTapSkips, want[i])
		}
	}
}
