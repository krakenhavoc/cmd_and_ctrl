package protocol

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #8121: a mana row whose rider the auto-tapper cannot read (Hourglass of
// the Lost's time counter) is marked auto_tap_skips; one whose rider
// declares its damage (a painland's) and a plain row are not.
func TestManaAbilityViewMarksARowTheAutoTapperSkipsForItsRider(t *testing.T) {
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
		},
	})
	g.BumpLayerVersionForTest()

	card := vehicleView(t, g, id)
	if len(card.ManaAbilities) != 3 {
		t.Fatalf("mana abilities: %d, want 3", len(card.ManaAbilities))
	}
	for i, want := range []bool{false, true, false} {
		if got := card.ManaAbilities[i].AutoTapSkips; got != want {
			t.Errorf("row %d (%s): auto_tap_skips %v, want %v", i, card.ManaAbilities[i].Label, got, want)
		}
	}
}
