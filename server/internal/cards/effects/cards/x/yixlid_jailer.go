package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// YixlidJailerOracle is Yixlid Jailer's oracle ID.
const YixlidJailerOracle = "1f55303e-1369-4e42-9ed4-36609887c7c1"

// Yixlid Jailer — Creature — Zombie Wizard {1}{B}, 2/1 (Future Sight; S82
// GAP9 seam S9-16, #6479):
//
//	"Cards in graveyards lose all abilities."
//
// A CR 613.1f removal over every graveyard, applied by the zone layer
// step (game/zone_layers.go), the step that already gives cards off the
// battlefield their layer-4 and layer-5 effects. The card's ability key
// is then empty (game.CatalogAbilityKey, through lostAllAbilities), so
// none of its own abilities functions from a graveyard: its triggers
// (Bloodghast), statics (Anger), activations (Reassembling Skeleton), its
// own ways to be cast from there (flashback, escape) and dredge. A
// permission another object grants over the graveyard is that object's
// ability, not the card's, and still applies. The removal is re-derived
// every pass, so it ends the moment Yixlid leaves the battlefield.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     YixlidJailerOracle,
		Name:         "Yixlid Jailer",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label:            "Cards in graveyards lose all abilities.",
			Layer:            game.Layer6Ability,
			RemovesAbilities: true,
			AffectsZones:     []game.ZoneKind{game.ZoneGraveyard},
			AppliesTo:        func(*game.Card, *game.Game, *game.Card) bool { return true },
			Apply:            func(*game.Characteristic, *game.Card, *game.Game, *game.Card) {},
		}},
	})
}
