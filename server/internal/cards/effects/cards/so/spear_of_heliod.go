package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Spear of Heliod — Legendary Enchantment Artifact {1}{W}{W}:
//
//	"Creatures you control get +1/+1.
//	 {1}{W}{W}, {T}: Destroy target creature that dealt damage to you
//	 this turn."
//
// The anthem is Glorious Anthem's. The ability's target clause reads
// the per-turn record of which creature objects dealt damage to you
// (#2149) and is checked again as the ability resolves (CR 608.2b).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fd66aa66-75a2-41b6-8d57-dc4b9c221ccb",
		Name:         "Spear of Heliod",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label:    "Creatures you control get +1/+1.",
			Anthem:   effects.AnthemOf(1, 1), // #7214, ADR 0242
			Layer:    game.Layer7PT,
			SubLayer: game.SubLayer7C_Modify,
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.IsCreature() && target.Controller == source.Controller
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.Power++
				c.Toughness++
			},
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{W}{W}, {T}: Destroy target creature that dealt damage to you this turn",
			Purpose: game.Purpose{Answers: game.AnswerRemove, DestroysTarget: true},
			Cost:    effects.Plus(effects.ManaCost("{1}{W}{W}"), effects.TapCost()),
			Targets: effects.TargetCreature("target creature that dealt damage to you this turn", effects.DealtDamageToYouThisTurn()),
			Effect:  effects.DestroyFirstLegalTarget,
		}},
	})
}
