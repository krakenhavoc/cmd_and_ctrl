package protocol

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// blight_x_ability_view_test.go — S9-12: an activated ability's "Blight X"
// (Blighted Nightmare) ships `blight_x`, the ceiling `blight_x_max` (the
// greatest toughness among the activator's creatures), `demands_x`, and
// the creature picker.

func TestAbilityViewCarriesBlightXAndItsCeiling(t *testing.T) {
	g := buildActiveGame(t)
	me := g.Seats[0].ID
	nightmare := uuid.New()
	g.Battlefield.PushTop(game.Card{InstanceID: nightmare, Name: "Blighted Nightmare", TypeLine: "Enchantment",
		OracleID: "00f06814-0419-4956-8003-c6a0b58ee330", Owner: me, Controller: me})
	giant := uuid.New()
	g.Battlefield.PushTop(game.Card{InstanceID: giant, Name: "Giant", TypeLine: "Creature — Giant",
		Power: 3, Toughness: 4, Owner: me, Controller: me})
	g.BumpLayerVersionForTest()

	ab := vehicleView(t, g, nightmare).ActivatedAbilities[0]
	if !ab.BlightX || ab.BlightXMax != 4 || !ab.DemandsX {
		t.Errorf("blight_x %v, blight_x_max %d, demands_x %v; want true, 4, true", ab.BlightX, ab.BlightXMax, ab.DemandsX)
	}
	if ab.BlightOptions == nil || len(ab.BlightOptions.Cards) != 1 || ab.BlightOptions.Cards[0] != giant.String() {
		t.Errorf("blight_options = %+v, want the Giant", ab.BlightOptions)
	}
}
