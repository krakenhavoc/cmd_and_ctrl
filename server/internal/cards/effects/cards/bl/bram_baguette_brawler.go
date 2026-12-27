package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Bram, Baguette Brawler — Legendary Creature — Human Peasant {1}{W}, 2/2
// (Unknown Event, S82 gap7 f053, #6479):
//
//	"When Bram, Baguette Brawler enters the battlefield, create a Food
//	 token.
//	 Each noncreature Food you control is an Equipment with equip {1} and
//	 "Equipped creature gets +1/+1.""
//
// Dan Lewis's shape (granted_equipment.go): a layer-4 static adds the
// Equipment type to each noncreature Food, and layer-6 grants give it the
// "Equipped creature gets +1/+1" static and equip {1}. The set is read each
// time, so a Food that becomes a creature leaves it at once.
//
// No simplification.
func init() {
	const (
		pumpGrant  = "bram-baguette-brawler/food-pump"
		equipGrant = "bram-baguette-brawler/food-equip"
	)
	pump := effects.PumpAttached(1, 1)
	pump.Label = "Equipped creature gets +1/+1."
	foods := func(target *game.Card, g *game.Game, source *game.Card) bool {
		return target.Controller == source.Controller && effects.FoodFor(g, source.Controller, *target) && !target.IsCreature()
	}
	effects.Register(effects.Spec{
		OracleID:     "dca99e27-9581-41f0-8769-03e37641febe",
		Name:         "Bram, Baguette Brawler",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Bram, Baguette Brawler — create a Food token", effects.Do(effects.CreateToken{Template: effects.FoodToken(), N: 1})),
		},
		Grants: []effects.AbilityGrant{
			{Key: pumpGrant, Static: []game.StaticAbility{pump}, Text: "Equipped creature gets +1/+1."},
			{Key: equipGrant, Activated: []effects.ActivatedAbility{effects.EquipAbility("{1}")}, Text: "Equip {1}"},
		},
		Static: []game.StaticAbility{
			effects.AreAlsoEquipment("Each noncreature Food you control is an Equipment with equip {1} and \"Equipped creature gets +1/+1.\"", foods),
			effects.Labelled(effects.ContinuesFromEarlierLayer(effects.GrantAbilities(foods, pumpGrant, equipGrant)),
				"Each noncreature Food you control has \"Equipped creature gets +1/+1\" and \"Equip {1}\"."),
		},
	})
}
