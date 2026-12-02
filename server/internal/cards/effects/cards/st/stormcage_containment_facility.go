package cardsst

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Stormcage Containment Facility — Plane — Unknown Planet (Doctor Who, #5473):
//
//	"Each creature card in your graveyard has escape. The escape cost is equal
//	 to the card's mana cost plus exile three other cards from your graveyard.
//	 Whenever chaos ensues, detain target creature an opponent controls."
//
// Underworld Breach's permission (a cast permission over the CARD in the
// graveyard, CR 702.138a) narrowed to creature cards; the escape cost is the
// card's own mana cost plus three other graveyard cards. Detain (CR 701.35)
// is Tax Collector's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "204ee01c-74ca-4c4c-92db-aebeebb89406",
		Name:         "Stormcage Containment Facility",
		Completeness: effects.CompletenessFull,
		CastPermissions: []game.CastPermission{{
			Zone:                    game.ZoneGraveyard,
			Filter:                  game.PermissionFilter{CardInZone: true, CreatureOnly: true},
			AltCostKey:              "escape",
			ExileOtherFromGraveyard: 3,
			Label:                   "Escape — its mana cost, Exile three other cards from your graveyard (Stormcage Containment Facility)",
		}},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverChaosEnsues("Stormcage Containment Facility — detain target creature an opponent controls",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					target, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					return effects.Detain{
						Match: func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return c.InstanceID == target },
						Label: "Stormcage Containment Facility — detain",
					}.Apply(ctx)
				}),
				effects.TargetCreature("target creature an opponent controls", effects.OpponentControls())),
		},
	})
}
