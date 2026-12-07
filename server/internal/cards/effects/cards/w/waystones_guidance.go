package cardsw

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Waystone's Guidance — Enchantment {1}{W} (Alchemy: Tarkir: Dragonstorm;
// S8-27, #6479):
//
//	"Attacking tokens you control get +1/+0.
//	 Whenever you cast your first creature spell each turn, that spell gains
//	 mobilize 1."
//
// Mobilize is a triggered ability (CR 702.181), so "that spell gains
// mobilize 1" is the mobilize trigger granted as an ability bundle (ADR 0093)
// to the creature spell, pinned to it and carried to the permanent it becomes
// (CR 400.7a; game.GrantAbilitiesToPermanentSpellForEffect) for as long as it
// stays on the battlefield. A spell countered before the trigger resolves
// gains nothing.
func init() {
	const mobilize = "waystones-guidance/mobilize-1"
	effects.Register(effects.Spec{
		OracleID:     "d2b9d1a7-0a41-4635-86dd-5ceb1522ce54",
		Name:         "Waystone's Guidance",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:       mobilize,
			Triggered: []game.TriggeredAbility{effects.Mobilize("Waystone's Guidance", 1)},
			Text:      "Mobilize 1",
		}},
		Static: []game.StaticAbility{{
			Label:                    "Attacking tokens you control get +1/+0.",
			Layer:                    game.Layer7PT,
			SubLayer:                 game.SubLayer7C_Modify,
			DependsOnAttackingStatus: true,
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.IsCreature() && effects.IsToken(*target) && target.Controller == source.Controller && target.AttackingTarget != uuid.Nil
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) { c.Power++ },
		}},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, effects.YouCastYourFirstCreatureSpellEachTurn,
				"Waystone's Guidance — that spell gains mobilize 1", effects.ThatPermanentSpellGainsBundle(mobilize)),
		},
	})
}
