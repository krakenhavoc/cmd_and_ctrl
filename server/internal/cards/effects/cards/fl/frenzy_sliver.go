package cardsfl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Frenzy Sliver — Creature — Sliver {1}{B}, 1/1 (Future Sight, S82, #5594):
//
//	"All Sliver creatures have frenzy 1. (Whenever a Sliver attacks and isn't
//	 blocked, it gets +1/+0 until end of turn.)"
//
// Frenzy is a triggered ability each Sliver has for itself (CR 702.67 in the
// reminder's words), so it is a triggered-ability grant to every Sliver on the
// battlefield, any controller's (Hunter Sliver's shape), each trigger
// controlled by that Sliver's own controller. The trigger is Murk Dwellers':
// it goes on the stack when the attacker becomes unblocked and pumps its own
// source +1/+0 until end of turn.
//
// No simplification.
func init() {
	const grant = "frenzy-sliver/frenzy"
	effects.Register(effects.Spec{
		OracleID:     "d512d4ae-5db3-4fe5-8017-6a942004712d",
		Name:         "Frenzy Sliver",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: grant,
			Triggered: []game.TriggeredAbility{
				effects.WhenAttacksAndIsNotBlockedEffect("Frenzy 1 — +1/+0 until end of turn",
					func(g *game.Game, item *game.StackItem, _ uuid.UUID) error {
						if !effects.OnBattlefield(g, item.SourceCardID) || effects.SourceIsNewObject(g, item) {
							return nil
						}
						return effects.BoostUntilEOT{Target: item.SourceCardID, Power: 1, Label: "Frenzy 1 — +1/+0"}.Apply(effects.NewContext(g, item))
					}),
			},
			Text: "Frenzy 1 (Whenever this creature attacks and isn't blocked, it gets +1/+0 until end of turn.)",
		}},
		Static: []game.StaticAbility{
			effects.TribalAbilityGrant(effects.TribeFilter{Tribes: []string{"Sliver"}}, grant),
		},
	})
}
