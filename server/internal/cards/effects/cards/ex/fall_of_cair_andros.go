package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Fall of Cair Andros — Enchantment {2}{R}:
//
//	"Whenever a creature an opponent controls is dealt excess
//	 noncombat damage, amass Orcs X, where X is that excess damage.
//	 {7}{R}: This enchantment deals 7 damage to target creature."
//
// The trigger is one creature dealt damage by one source or several at once
// (ThatMuchDamage, ADR 0108), so X is all the excess damage dealt to that
// creature then, and two creatures dealt excess damage together are two
// triggers. The activated ability is a plain targeted 7 damage.
//
// Deathtouch is read off the damaging source (excess_damage.go): one
// point is lethal from it, so everything past the first is excess.
func init() {
	const label = "Fall of Cair Andros — amass Orcs X, where X is that excess damage"
	effects.Register(effects.Spec{
		OracleID:     "33c0a8c0-d1d9-4b03-869d-65dab8ace3df",
		Name:         "Fall of Cair Andros",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventDealDamage},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.ExcessNoncombatDamageToOpponentCreature(ev, source, g) > 0
			},
			Key:        label,
			AtBatchEnd: effects.ThatMuchDamage(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				if item.Trigger == nil {
					return nil
				}
				return effects.Amass{Subtype: "Orc", N: item.Trigger.Event.ExcessDamage}.Apply(effects.NewContext(g, item))
			},
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{7}{R}: This enchantment deals 7 damage to target creature.",
			Cost:    effects.ManaCost("{7}{R}"),
			Targets: effects.TargetCreature("target creature"),
			Purpose: effects.ForTargets(effects.DamageToTarget(0, 7)),
			Effect:  effects.DealDamageToTheTarget(7),
		}},
	})
}
