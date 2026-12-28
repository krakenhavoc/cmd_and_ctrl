package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// graveyard_ability_fuel_test.go — #9054: a card whose own ability works
// from the graveyard is dearer fuel than a dead instant.

func TestFuelKeepsGraveyardAbilities(t *testing.T) {
	const (
		idBridge  = "20000000-0000-0000-0000-000000000011"
		idUnearth = "20000000-0000-0000-0000-000000000012"
		idBolt    = "20000000-0000-0000-0000-000000000013"
		idVanilla = "20000000-0000-0000-0000-000000000014"
		idTheirs  = "20000000-0000-0000-0000-000000000015"
	)
	bridgeRows := func(c *protocol.CardView) {
		c.AbilityRows = []protocol.AbilityRowView{
			{Kind: "triggered", Label: "create a 2/2 black Zombie creature token", InGraveyard: true},
			{Kind: "triggered", Label: "exile this card", InGraveyard: true},
		}
	}
	unearth := func(c *protocol.CardView) {
		c.Power, c.Toughness = 2, 2
		c.ZoneAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: "Unearth {B}", ManaCost: "{B}"}}
	}
	bears := func(c *protocol.CardView) { c.Power, c.Toughness = 2, 2 }
	yard := withGraveyard(
		graveyardCardView(idBridge, 0, "Bridge from Below", "Enchantment", "{B}{B}{B}", bridgeRows),
		graveyardCardView(idUnearth, 0, "Dregscape Zombie", "Creature — Zombie", "{1}{B}", unearth),
		graveyardCardView(idBolt, 0, "Lightning Bolt", "Instant", "{R}"),
		graveyardCardView(idVanilla, 0, "Grizzly Bears", "Creature — Bear", "{1}{G}", bears),
	)
	v := newView([]protocol.PlayerView{newSeat(0, yard),
		newSeat(1, withGraveyard(graveyardCardView(idTheirs, 1, "Bridge from Below", "Enchantment", "{B}{B}{B}", bridgeRows)))})

	on := policyFuelPrices(t, heuristic.New(), v, idBridge, idUnearth, idBolt, idVanilla, idTheirs)
	if !(on[idBolt] < on[idBridge]) {
		t.Errorf("Bridge from Below (%.2f) must be dearer fuel than a dead Lightning Bolt (%.2f)", on[idBridge], on[idBolt])
	}
	if !(on[idVanilla] < on[idUnearth]) {
		t.Errorf("an unearth creature (%.2f) must be dearer fuel than a vanilla creature card (%.2f)", on[idUnearth], on[idVanilla])
	}
	if on[idTheirs] > on[idBolt] {
		t.Errorf("an opponent's Bridge from Below (%.2f) is not the bot's to use; want no dearer than Lightning Bolt (%.2f)", on[idTheirs], on[idBolt])
	}

	off := policyFuelPrices(t, withConfig(func(c *heuristic.Config) { c.FuelKeepsGraveyardAbilities = false }), v, idBridge, idUnearth, idBolt, idVanilla)
	if off[idBridge] != off[idBolt] {
		t.Errorf("with the switch off Bridge from Below and Lightning Bolt are both idle fuel, as before: got %.2f and %.2f", off[idBridge], off[idBolt])
	}
	if off[idUnearth] != off[idVanilla] {
		t.Errorf("with the switch off the unearth creature and the vanilla one cost the same, as before: got %.2f and %.2f", off[idUnearth], off[idVanilla])
	}
}
