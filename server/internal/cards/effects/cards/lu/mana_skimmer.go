package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mana Skimmer — Creature — Leech {3}{B}, 2/2 (Time Spiral, #5596):
//
//	"Flying
//	 Whenever this creature deals damage to a player, tap target land that
//	 player controls. That land doesn't untap during its controller's next
//	 untap step."
//
// Somnophore's damage trigger (any damage to a player, combat or not) aimed at
// a land the damaged player controls; the tap and the hold are Berg Strider's
// TapAndFreeze (CR 502.3).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "713eba2e-d19d-4056-b224-f93857dbdafe",
		Name:            "Mana Skimmer",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{{
			Watches:     []game.EventKind{game.EventDealDamage},
			AppliesTo:   effects.ThisDealtDamageToAPlayer,
			Key:         "Mana Skimmer — tap target land that player controls; it doesn't untap during its controller's next untap step",
			DamageWatch: game.DamageWatch{BySelf: true},
			Targets:     effects.ControlledByThatPlayer(effects.TargetPermanent("target land that player controls", effects.Land())),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				return effects.TapAndFreeze{Targets: effects.HoldTargetIDs(ctx), Label: "Mana Skimmer — it doesn't untap during its controller's next untap step"}.Apply(ctx)
			},
		}},
	})
}
