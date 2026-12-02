package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Darksteel Garrison — Artifact — Fortification {2} (Future Sight, S82, #5594):
//
//	"Fortified land has indestructible.
//	 Whenever fortified land becomes tapped, target creature gets +1/+1 until
//	 end of turn.
//	 Fortify {3}"
//
// Fortify is CR 702.67a's sorcery-speed attach to a land you control
// (S82GapB60FortifyAbility). Indestructible is a layer 6 grant to the land;
// the trigger watches the attached land becoming tapped (Blight's condition,
// which reads the attachment, not the card type) and asks for a creature.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "48bf020e-45b9-4c27-82e0-80d942656a67",
		Name:         "Darksteel Garrison",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.GrantToAttached("indestructible")},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.TriggerWithPurpose(
					effects.OnAny([]game.EventKind{game.EventTapCard, game.EventAttack}, effects.EnchantedPermanentBecameTapped,
						"Darksteel Garrison — target creature gets +1/+1 until end of turn",
						func(g *game.Game, item *game.StackItem) error {
							ctx := effects.NewContext(g, item)
							t, ok := ctx.ClauseTarget(0)
							if !ok || t.Kind != game.TargetCard {
								return nil
							}
							return effects.BoostUntilEOT{Target: t.ID, Power: 1, Toughness: 1, Label: "Darksteel Garrison — +1/+1"}.Apply(ctx)
						}),
					effects.ForTargets(effects.BenefitUntilEOT(0, 1, 1))),
				effects.TargetCreature("target creature")),
		},
		Activated: []effects.ActivatedAbility{effects.S82GapB60FortifyAbility("{3}")},
	})
}
